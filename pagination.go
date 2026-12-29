package lexwareoffice

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// ContactListOptions contains optional filters and a page size from 1 to 250.
type ContactListOptions struct {
	Name     *string
	Email    *string
	Number   *int
	Customer *bool
	Vendor   *bool
	Size     *int
}

// RecurringTemplateListOptions orders the templates. Direction defaults to
// descending and applies only with Sort.
type RecurringTemplateListOptions struct {
	Sort      *RecurringTemplateSort
	Direction *SortDirection
	Size      *int
}

// VoucherlistOptions contains optional filters and a page size from 1 to 250.
// Empty Types or Statuses match every value. Lexware does not combine
// VoucherStatusOverdue with other statuses. Dates use yyyy-MM-dd and include
// the whole day. Direction defaults to descending and applies only with Sort.
type VoucherlistOptions struct {
	Types           []VoucherType
	Statuses        []VoucherStatus
	Archived        *bool
	ContactID       *string
	VoucherDateFrom *string
	VoucherDateTo   *string
	CreatedDateFrom *string
	CreatedDateTo   *string
	UpdatedDateFrom *string
	UpdatedDateTo   *string
	VoucherNumber   *string
	Sort            *VoucherlistSort
	Direction       *SortDirection
	Size            *int
}

type RecurringTemplates struct{ transport *transport }
type Voucherlist struct{ transport *transport }

// ArticleListOptions contains optional filters and a page size from 1 to 250.
type ArticleListOptions struct {
	ArticleNumber *string
	GTIN          *string
	Type          *ArticleType
	Size          *int
}

// List returns a lazy sequence. Iterating again restarts at page zero.
// A request or decoding failure appears as the final item with a non-nil error.
func (r Contacts) List(ctx context.Context, options ...ContactListOptions) (iter.Seq2[Contact, error], error) {
	filter, err := oneOption(options)
	if err != nil {
		return nil, err
	}
	query := make(url.Values)
	setSearchText(query, "name", filter.Name)
	setSearchText(query, "email", filter.Email)
	if filter.Number != nil {
		query.Set("number", strconv.Itoa(*filter.Number))
	}
	setFlag(query, "customer", filter.Customer)
	setFlag(query, "vendor", filter.Vendor)
	return pages[Contact](ctx, r.transport, "contacts", query, filter.Size)
}

// List returns a lazy sequence. Iterating again restarts at page zero.
// A request or decoding failure appears as the final item with a non-nil error.
func (r Articles) List(ctx context.Context, options ...ArticleListOptions) (iter.Seq2[Article, error], error) {
	filter, err := oneOption(options)
	if err != nil {
		return nil, err
	}
	query := make(url.Values)
	setFilter(query, "articleNumber", filter.ArticleNumber)
	setFilter(query, "gtin", filter.GTIN)
	if filter.Type != nil {
		if err := checkEnum(*filter.Type); err != nil {
			return nil, err
		}
		setFilter(query, "type", filter.Type)
	}
	return pages[Article](ctx, r.transport, "articles", query, filter.Size)
}

func (r RecurringTemplates) Get(ctx context.Context, id string) (RecurringTemplate, error) {
	return getRecord[RecurringTemplate](ctx, r.transport, "recurring-templates", id)
}

// List returns a lazy sequence. Iterating again restarts at page zero.
// A request or decoding failure appears as the final item with a non-nil error.
func (r RecurringTemplates) List(ctx context.Context, options ...RecurringTemplateListOptions) (iter.Seq2[RecurringTemplate, error], error) {
	filter, err := oneOption(options)
	if err != nil {
		return nil, err
	}
	query := make(url.Values)
	if err := setSort(query, filter.Sort, filter.Direction); err != nil {
		return nil, err
	}
	return pages[RecurringTemplate](ctx, r.transport, "recurring-templates", query, filter.Size)
}

// List returns a lazy sequence of at most 10,000 entries, the limit Lexware
// sets for a query. Iterating again restarts at page zero.
// A request or decoding failure appears as the final item with a non-nil error.
func (r Voucherlist) List(ctx context.Context, options ...VoucherlistOptions) (iter.Seq2[VoucherlistEntry, error], error) {
	filter, err := oneOption(options)
	if err != nil {
		return nil, err
	}
	if len(filter.Statuses) > 1 && slices.Contains(filter.Statuses, VoucherStatusOverdue) {
		return nil, fmt.Errorf("the overdue status cannot be combined with other statuses")
	}
	if filter.ContactID != nil && !uuid.MatchString(*filter.ContactID) {
		return nil, fmt.Errorf("expected a contact UUID, got %q", *filter.ContactID)
	}
	query := make(url.Values)
	if err := setList(query, "voucherType", filter.Types); err != nil {
		return nil, err
	}
	if err := setList(query, "voucherStatus", filter.Statuses); err != nil {
		return nil, err
	}
	if err := setSort(query, filter.Sort, filter.Direction); err != nil {
		return nil, err
	}
	setFlag(query, "archived", filter.Archived)
	setFilter(query, "contactId", filter.ContactID)
	setFilter(query, "voucherDateFrom", filter.VoucherDateFrom)
	setFilter(query, "voucherDateTo", filter.VoucherDateTo)
	setFilter(query, "createdDateFrom", filter.CreatedDateFrom)
	setFilter(query, "createdDateTo", filter.CreatedDateTo)
	setFilter(query, "updatedDateFrom", filter.UpdatedDateFrom)
	setFilter(query, "updatedDateTo", filter.UpdatedDateTo)
	setSearchText(query, "voucherNumber", filter.VoucherNumber)
	return pages[VoucherlistEntry](ctx, r.transport, "voucherlist", query, filter.Size)
}

type stringEnum interface {
	~string
	wireEnum
}

// setList joins values with a comma. The mandatory voucherlist filters use
// "any" for no restriction.
func setList[T stringEnum](query url.Values, key string, values []T) error {
	if len(values) == 0 {
		query.Set(key, "any")
		return nil
	}
	names := make([]string, len(values))
	for i, value := range values {
		if err := checkEnum(value); err != nil {
			return err
		}
		names[i] = string(value)
	}
	query.Set(key, strings.Join(names, ","))
	return nil
}

func setSort[T stringEnum](query url.Values, sort *T, direction *SortDirection) error {
	order := SortDirectionDescending
	if direction != nil {
		order = *direction
	}
	if err := checkEnum(order); err != nil {
		return err
	}
	if sort == nil {
		return nil
	}
	if err := checkEnum(*sort); err != nil {
		return err
	}
	query.Set("sort", string(*sort)+","+string(order))
	return nil
}

func setFlag(query url.Values, key string, value *bool) {
	if value != nil {
		query.Set(key, strconv.FormatBool(*value))
	}
}

// searchEncoder leaves existing entities as they are.
var searchEncoder = strings.NewReplacer("&amp;", "&amp;", "&lt;", "&lt;", "&gt;", "&gt;", "&", "&amp;", "<", "&lt;", ">", "&gt;")

// setSearchText encodes a filter that Lexware matches against HTML-encoded text.
func setSearchText(query url.Values, key string, value *string) {
	if value != nil {
		query.Set(key, searchEncoder.Replace(*value))
	}
}

func setFilter[T ~string](query url.Values, key string, value *T) {
	if value != nil {
		query.Set(key, string(*value))
	}
}

func pages[T any](ctx context.Context, t *transport, group string, query url.Values, size *int) (iter.Seq2[T, error], error) {
	pageSize := 25
	if size != nil {
		pageSize = *size
	}
	if pageSize < 1 || pageSize > 250 {
		return nil, fmt.Errorf("page size must be between 1 and 250")
	}
	query.Set("size", strconv.Itoa(pageSize))
	return func(yield func(T, error) bool) {
		var zero T
		params := maps.Clone(query)
		req := request{method: http.MethodGet, path: group, query: params, accept: "application/json"}
		for page := 0; ; page++ {
			params.Set("page", strconv.Itoa(page))
			res, err := t.send(ctx, req)
			if err != nil {
				yield(zero, err)
				return
			}
			var data struct {
				Number  *int             `json:"number"`
				Last    *bool            `json:"last"`
				Content []jsontext.Value `json:"content"`
			}
			err = json.Unmarshal(res.Body, &data)
			if err != nil || data.Number == nil || *data.Number != page || data.Last == nil || data.Content == nil {
				yield(zero, exception("Invalid page number, last flag or content.", res.Status, err))
				return
			}
			if len(data.Content) == 0 && !*data.Last {
				yield(zero, exception("Nonterminal Lexware Office page has no items.", res.Status, nil))
				return
			}
			for _, raw := range data.Content {
				if err := ctx.Err(); err != nil {
					yield(zero, err)
					return
				}
				item, err := FromJSON[T](raw)
				if err != nil {
					yield(zero, exception("Invalid item in Lexware Office page.", res.Status, err))
					return
				}
				if !yield(item, nil) {
					return
				}
			}
			if *data.Last {
				return
			}
		}
	}, nil
}
