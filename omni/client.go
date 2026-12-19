package omni

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	omnismithsdk "github.com/omnismith-sdk/go"

	"github.com/omnismith-apps/go-kit/schema"
)

// DefaultBaseURL is the production API.
const DefaultBaseURL = "https://api.omnismith.io/v1"

// DefaultRetries is the number of retries of a transient error (429, 5xx)
// that command-line tools can use for Settings.Retries.
const DefaultRetries = 3

// DefaultAppName is the User-Agent product name when Settings.AppName is empty.
const DefaultAppName = "go-kit"

// Settings configures a Client. Token and ProjectID are secrets and tenant ids.
// Never log them.
type Settings struct {
	BaseURL   string        // "" = DefaultBaseURL
	Token     string        // required: the access token
	ProjectID string        // required: the project id
	Timeout   time.Duration // per attempt; 0 = 15s
	Retries   int           // transient retries; 0 or less = none
	AppName   string        // for the User-Agent; "" = DefaultAppName
	Version   string        // for the User-Agent; "" = "dev"
	Logger    *slog.Logger  // nil = slog.Default()
	// Transport is the base round tripper (nil = http.DefaultTransport).
	Transport http.RoundTripper
}

// Client is a client for the Omnismith API. It implements schema.API and the
// entity operations on top of the official SDK.
type Client struct {
	sdk *omnismithsdk.APIClient
	log *slog.Logger
}

// New builds a client. It performs no network I/O.
func New(s Settings) (*Client, error) {
	if strings.TrimSpace(s.Token) == "" {
		return nil, errors.New("omnismith: access token is empty")
	}
	if strings.TrimSpace(s.ProjectID) == "" {
		return nil, errors.New("omnismith: project id is empty")
	}
	if s.BaseURL == "" {
		s.BaseURL = DefaultBaseURL
	}
	if s.Timeout == 0 {
		s.Timeout = 15 * time.Second
	}
	if s.Retries < 0 {
		s.Retries = 0
	}
	if s.AppName == "" {
		s.AppName = DefaultAppName
	}
	if s.Version == "" {
		s.Version = "dev"
	}
	if s.Logger == nil {
		s.Logger = slog.Default()
	}
	cfg := omnismithsdk.NewConfiguration()
	cfg.Servers = omnismithsdk.ServerConfigurations{{URL: strings.TrimRight(s.BaseURL, "/")}}
	cfg.AddDefaultHeader("Authorization", "Bearer "+s.Token)
	cfg.AddDefaultHeader("X-Omnismith-Project-Id", s.ProjectID)
	cfg.UserAgent = s.AppName + "/" + s.Version
	cfg.HTTPClient = &http.Client{Transport: newTransport(s.Transport, s.Timeout, s.Retries, cfg.UserAgent)}
	return &Client{sdk: omnismithsdk.NewAPIClient(cfg), log: s.Logger}, nil
}

var _ schema.API = (*Client)(nil)

// ReadSchema implements schema.API. Templates or attributes without
// a slug cannot be matched and are skipped.
func (c *Client) ReadSchema(ctx context.Context) (schema.Current, error) {
	res, resp, err := c.sdk.SchemaAPI.GetProjectSchema(ctx).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return schema.Current{}, mapErr("read schema", resp, err)
	}
	cur := schema.Current{Templates: map[string]schema.CurrentTemplate{}, Attributes: map[string]schema.CurrentAttribute{}}
	for _, t := range res.Templates {
		slug := t.GetSlug()
		if slug == "" {
			continue
		}
		ct := schema.CurrentTemplate{ID: t.GetId(), Slug: slug, Name: t.GetName()}
		for _, a := range t.Attributes {
			ct.AttributeIDs = append(ct.AttributeIDs, a.GetId())
		}
		cur.Templates[slug] = ct
	}
	for _, a := range res.Attributes {
		slug := a.GetSlug()
		if slug == "" {
			continue
		}
		ca := schema.CurrentAttribute{ID: a.GetId(), Slug: slug, Name: a.GetName(), Type: a.GetType()}
		if ref, ok := a.GetReferenceOk(); ok && ref != nil {
			ca.RefTemplateID = ref.GetTargetTemplateId()
		}
		for _, o := range a.GetOptions() {
			ca.Options = append(ca.Options, o.GetValue())
			if ca.OptionIDs == nil {
				ca.OptionIDs = map[string]string{}
			}
			ca.OptionIDs[o.GetValue()] = o.GetId()
		}
		cur.Attributes[slug] = ca
	}
	return cur, nil
}

// MyPermissions returns the permission strings of the token. A caller can use it to check access before it writes.
func (c *Client) MyPermissions(ctx context.Context) ([]string, error) {
	res, resp, err := c.sdk.AuthAPI.GetMyPermissions(ctx).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return nil, mapErr("read permissions", resp, err)
	}
	return res.GetData(), nil
}

// CreateTemplate implements schema.API.
func (c *Client) CreateTemplate(ctx context.Context, p schema.CreateTemplateParams) (string, error) {
	req := omnismithsdk.NewCreateTemplateRequest(p.Name)
	req.SetSlug(p.Slug)
	if p.Description != "" {
		req.SetDescription(p.Description)
	}
	res, resp, err := c.sdk.TemplatesAPI.CreateTemplate(ctx).CreateTemplateRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return "", mapErr("create template "+p.Slug, resp, err)
	}
	return res.GetId(), nil
}

// CreateAttribute implements schema.API.
func (c *Client) CreateAttribute(ctx context.Context, p schema.CreateAttributeParams) (string, error) {
	at, dt, err := enums(p.Kind)
	if err != nil {
		return "", err
	}
	req := omnismithsdk.NewCreateAttributeRequest(p.Name, at, dt)
	req.SetSlug(p.Slug)
	if p.Description != "" {
		req.SetDescription(p.Description)
	}
	if len(p.TemplateIDs) > 0 {
		req.SetTemplateIds(p.TemplateIDs)
	}
	if p.Kind == schema.KindReference {
		ref := omnismithsdk.NewCreateAttributeRequestReferenceConfig()
		ref.SetTargetTemplateId(p.RefTemplateID)
		ref.SetTargetAttributeId(p.RefDisplayID)
		req.SetReferenceConfig(*ref)
	}
	res, resp, err := c.sdk.AttributesAPI.CreateAttribute(ctx).CreateAttributeRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return "", mapErr("create attribute "+p.Slug, resp, err)
	}
	return res.GetId(), nil
}

// AddListOption implements schema.API.
func (c *Client) AddListOption(ctx context.Context, attributeID, value string) (string, error) {
	req := omnismithsdk.NewAddListItemRequest(value)
	res, resp, err := c.sdk.AttributesAPI.CreateAttributeItem(ctx, attributeID).AddListItemRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	if err != nil {
		return "", mapErr(fmt.Sprintf("add option %q", value), resp, err)
	}
	return res.GetId(), nil
}

// BindAttribute implements schema.API. The platform call replaces the
// attribute's template list, so templateIDs must be the full desired set.
func (c *Client) BindAttribute(ctx context.Context, attributeID string, templateIDs []string) error {
	req := omnismithsdk.NewPatchAttributeRequest()
	req.SetTemplateIds(templateIDs)
	resp, err := c.sdk.AttributesAPI.PatchAttribute(ctx, attributeID).PatchAttributeRequest(*req).Execute() //nolint:bodyclose // Execute drains and closes the body
	return mapErr("bind attribute", resp, err)
}

// enums maps a schema kind to the platform's attribute_type / data_type.
func enums(k schema.Kind) (attributeType, dataType int32, err error) {
	switch k {
	case schema.KindText:
		return 0, 0, nil
	case schema.KindNumber:
		return 0, 1, nil
	case schema.KindBoolean:
		return 0, 2, nil
	case schema.KindDatetime:
		return 0, 3, nil
	case schema.KindDate:
		return 0, 4, nil
	case schema.KindMetric:
		return 1, 1, nil
	case schema.KindList:
		return 2, 0, nil
	case schema.KindReference:
		return 3, 0, nil
	}
	return 0, 0, fmt.Errorf("omnismith: kind %q cannot be created", k)
}
