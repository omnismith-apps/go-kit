package omni

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	omnismithsdk "github.com/omnismith-sdk/go"
)

// EntitySummary is one record that FindEntities found.
type EntitySummary struct {
	// ID is the id of the record.
	ID string
	// CreatedAt is the time that the platform created the record.
	CreatedAt time.Time
	// Key is the external key of the record, or "" when it has none.
	Key string
}

// FindEntities returns the records of the template (by id) whose attribute
// attrSlug equals value, oldest first, with the external key of each record.
// It returns at most 50 records. The search index can lag recent writes.
func (c *Client) FindEntities(ctx context.Context, templateID, attrSlug, value string) ([]EntitySummary, error) {
	filter := omnismithsdk.NewEntityFilter(attrSlug, "eq")
	filter.SetValue(omnismithsdk.EntityFilterValue{String: &value})
	req := omnismithsdk.NewSearchEntitiesRequest()
	req.SetFilterGroups([][]omnismithsdk.EntityFilter{{*filter}})
	req.SetFields([]string{attrSlug})
	res, resp, err := c.sdk.EntityAPI.SearchEntities(ctx, templateID).SearchEntitiesRequest(*req).
		SortField("created_at").SortDirection("asc").Limit(50).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return nil, mapErr("search entities", resp, err)
	}
	var out []EntitySummary
	for _, e := range res.GetData() {
		out = append(out, EntitySummary{ID: e.GetId(), CreatedAt: e.GetCreatedAt(), Key: e.GetExternalKey()})
	}
	return out, nil
}

// EntityByKey returns the live record of the template
// holding key. Only the id is wanted, so the projection asks
// for the standard fields only.
func (c *Client) EntityByKey(ctx context.Context, templateSlug, key string) (string, bool, error) {
	res, resp, err := c.sdk.EntityAPI.GetEntityByKey(ctx, templateSlug).Key(key).Execute() //nolint:bodyclose // Execute drains and closes the body
	if id, ok := idDespiteDecodeError(resp, err); ok {
		return id, true, nil
	}
	if err != nil {
		err = mapErr("get entity by key", resp, err)
		if errors.Is(err, ErrNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	return res.GetId(), true, nil
}

// idDespiteDecodeError reads the id of a 2xx entity response the SDK could
// not decode. The oneOf decoder of SDK v1.0.18 and v1.0.20 for
// attribute_values rejects an empty object, which is what the API returns for
// a record with no values (see docs/omnismith-api-notes.md).
func idDespiteDecodeError(resp *http.Response, err error) (string, bool) {
	var gen *omnismithsdk.GenericOpenAPIError
	if err == nil || resp == nil || resp.StatusCode/100 != 2 || !errors.As(err, &gen) {
		return "", false
	}
	var body struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(gen.Body(), &body) != nil || body.ID == "" {
		return "", false
	}
	return body.ID, true
}

// UpsertByKey is one atomic create-or-update by key
// A 409 is recognisable as ErrKeyTaken.
func (c *Client) UpsertByKey(ctx context.Context, templateSlug, key string, attrs map[string]any) (string, bool, error) {
	values, err := plainValues("upsert entity", attrs)
	if err != nil {
		return "", false, err
	}
	req := omnismithsdk.NewUpsertEntityByKeyRequest(key, values)
	res, resp, err := c.sdk.EntityAPI.UpsertEntityByKey(ctx, templateSlug).UpsertEntityByKeyRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return "", false, mapErr("upsert entity by key", resp, err)
	}
	return res.GetId(), res.GetCreated(), nil
}

// CreateEntity creates an entity without a key. Resolution no longer uses
// it; tests that run against a real project use it to seed records without a key.
func (c *Client) CreateEntity(ctx context.Context, templateSlug string, attrs map[string]any) (string, error) {
	values, err := plainValues("create entity", attrs)
	if err != nil {
		return "", err
	}
	req := omnismithsdk.NewCreateEntityRequest(values)
	res, resp, err := c.sdk.EntityAPI.CreateEntity(ctx, templateSlug).CreateEntityRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return "", mapErr("create entity", resp, err)
	}
	return res.GetId(), nil
}

// plainValues renders attribute values as the SDK's scalar union: strings,
// numbers or booleans according to their Go type.
func plainValues(op string, attrs map[string]any) (map[string]omnismithsdk.EntityAttributesInputValue, error) {
	values := make(map[string]omnismithsdk.EntityAttributesInputValue, len(attrs))
	for slug, v := range attrs {
		var in omnismithsdk.EntityAttributesInputValue
		switch x := v.(type) {
		case string:
			in.String = &x
		case bool:
			in.Bool = &x
		case float64:
			in.Float64 = &x
		case int:
			f := float64(x)
			in.Float64 = &f
		default:
			return nil, fmt.Errorf("%s: unsupported value type %T for %s", op, v, slug)
		}
		values[slug] = in
	}
	return values, nil
}

// SetEntityKey gives an existing record an external key. It sends a partial
// update that carries only the key. A key that another record holds gives
// ErrKeyTaken. Use it only on a record that has no key: it replaces a key.
func (c *Client) SetEntityKey(ctx context.Context, entityID, key string) error {
	req := omnismithsdk.NewUpdateEntityRequest()
	req.SetExternalKey(key)
	resp, err := c.sdk.EntityAPI.UpdateEntity(ctx, entityID).UpdateEntityRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	return mapErr("set entity key", resp, err)
}

// KeyedEntity is the id and the external key of one record, with the stored
// ids of the list and reference attributes that the search asked for.
type KeyedEntity struct {
	// ID is the id of the record. Key is its external key.
	ID, Key string
	// Links maps an attribute slug to a list item id or a referenced entity id.
	Links map[string]string
}

const (
	// searchPage is the number of records in one search request: the API maximum.
	searchPage = 100
	// maxSearchPages stops a search that does not end.
	maxSearchPages = 2000
)

// RecordsWhereTrue returns each record of the template whose boolean
// attribute boolSlug is true, with the stored ids of the list and reference
// attributes links. It reads the pages in id order until a page is not full.
// A record without a key is not returned. The search index can lag the most
// recent writes.
func (c *Client) RecordsWhereTrue(ctx context.Context, templateSlug, boolSlug string, links ...string) ([]KeyedEntity, error) {
	filter := omnismithsdk.NewEntityFilter(boolSlug, "eq")
	filter.SetValue(omnismithsdk.StringAsEntityFilterValue(omnismithsdk.PtrString("true")))
	req := omnismithsdk.NewSearchEntitiesRequest()
	req.SetFilterGroups([][]omnismithsdk.EntityFilter{{*filter}})
	req.SetFields(append([]string{boolSlug}, links...))
	var out []KeyedEntity
	for page := range maxSearchPages {
		res, resp, err := c.sdk.EntityAPI.SearchEntities(ctx, templateSlug).SearchEntitiesRequest(*req).
			SortField("id").SortDirection("asc").Limit(searchPage).Offset(int32(page * searchPage)).Execute() //nolint:bodyclose // Execute drains and closes the body
		if err != nil {
			return nil, mapErr("search entities", resp, err)
		}
		data := res.GetData()
		for _, e := range data {
			k := e.GetExternalKey()
			if k == "" {
				continue
			}
			ke := KeyedEntity{ID: e.GetId(), Key: k, Links: map[string]string{}}
			for _, slug := range links {
				if id := e.GetReferenceEntityIds()[slug]; id != "" {
					ke.Links[slug] = id
				} else if id := e.GetListItemIds()[slug]; id != "" {
					ke.Links[slug] = id
				}
			}
			out = append(out, ke)
		}
		if len(data) < searchPage {
			return out, nil
		}
	}
	return nil, fmt.Errorf("search entities: more than %d records", maxSearchPages*searchPage)
}

// ChartPoint is one bucket of a metric series.
type ChartPoint struct {
	// At is the start time of the bucket.
	At time.Time
	// Value is the aggregated value of the bucket.
	Value float64
}

// EntityChart reads metrics back as time series, keyed by attribute id.
// It is a read for tests and acceptance checks: the platform accepts a metric
// ingest with HTTP 202, and this call proves that the ingest worked.
//
// start and end are sent as Unix epoch seconds. The endpoint accepts
// milliseconds too, but it then returns an empty series without an error.
// bucketWidth is one of the interval strings of the platform ("1 second",
// "1 minute", and so on). The default is "1 hour", which merges a short run
// into one point. aggregateFunc is for example "avg" or "last". An empty
// bucketWidth or aggregateFunc leaves the SDK default in place ("1 hour" and
// "avg").
func (c *Client) EntityChart(ctx context.Context, entityID string, attributeIDs []string, start, end time.Time, bucketWidth, aggregateFunc string) (map[string][]ChartPoint, error) {
	req := c.sdk.EntityAPI.GetEntityChart(ctx, entityID).
		AttributeIds(strings.Join(attributeIDs, ",")).
		Start(start.Unix()).
		End(end.Unix())
	if bucketWidth != "" {
		req = req.BucketWidth(bucketWidth)
	}
	if aggregateFunc != "" {
		req = req.AggregateFunc(aggregateFunc)
	}
	res, resp, err := req.Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return nil, mapErr("entity chart", resp, err)
	}
	out := map[string][]ChartPoint{}
	for _, s := range res.GetSeries() {
		id := s.GetAttributeId()
		for _, p := range s.GetData() {
			out[id] = append(out[id], ChartPoint{At: p.GetTime(), Value: p.GetValue()})
		}
	}
	return out, nil
}

// EntityValues reads the current dimension values of a record as slug to
// value, with the values as the strings that the API returns. It reads only
// the given slugs when there are any. It is a read for tests and acceptance
// checks.
//
// The API returns attribute_values as a map from slug to value, or, in the
// verbose form, as an array of {slug, value} objects. This function accepts
// both.
func (c *Client) EntityValues(ctx context.Context, entityID string, slugs ...string) (map[string]string, error) {
	req := c.sdk.EntityAPI.GetEntity(ctx, entityID)
	if len(slugs) > 0 {
		// The parameter is declared with style form and explode false, so the
		// SDK sends fields=a,b. A repeated fields= would keep only the last.
		req = req.Fields(slugs)
	}
	res, resp, err := req.Execute() //nolint:bodyclose // Execute drains and closes the body
	if vals, ok := valuesDespiteDecodeError(resp, err); ok {
		return vals, nil
	}
	if err != nil {
		return nil, mapErr("get entity", resp, err)
	}
	out := map[string]string{}
	av := res.GetAttributeValues()
	if m := av.MapmapOfStringstring; m != nil {
		for k, v := range *m {
			out[k] = v
		}
	}
	if arr := av.ArrayOfEntityAttributeValue; arr != nil {
		for _, v := range *arr {
			if slug := v.GetSlug(); slug != "" {
				out[slug] = v.GetValue()
			}
		}
	}
	return out, nil
}

// valuesDespiteDecodeError reads the attribute values of a 2xx entity
// response that the SDK could not decode. The oneOf decoder of SDK v1.0.20
// rejects an empty attribute_values object. The API sends that object when
// every projected value is empty (see docs/omnismith-api-notes.md).
func valuesDespiteDecodeError(resp *http.Response, err error) (map[string]string, bool) {
	var gen *omnismithsdk.GenericOpenAPIError
	if err == nil || resp == nil || resp.StatusCode/100 != 2 || !errors.As(err, &gen) {
		return nil, false
	}
	var body struct {
		Values json.RawMessage `json:"attribute_values"`
	}
	if json.Unmarshal(gen.Body(), &body) != nil {
		return nil, false
	}
	out := map[string]string{}
	var compact map[string]json.RawMessage
	if json.Unmarshal(body.Values, &compact) == nil {
		for k, raw := range compact {
			out[k] = rawText(raw)
		}
		return out, true
	}
	var verbose []struct {
		Slug  string          `json:"slug"`
		Value json.RawMessage `json:"value"`
	}
	if json.Unmarshal(body.Values, &verbose) == nil {
		for _, v := range verbose {
			if v.Slug != "" {
				out[v.Slug] = rawText(v.Value)
			}
		}
		return out, true
	}
	return nil, false
}

// rawText renders a JSON value as text: a string without its quotes, null as
// an empty string, and any other value as its JSON text.
func rawText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	if string(raw) == "null" {
		return ""
	}
	return string(raw)
}
