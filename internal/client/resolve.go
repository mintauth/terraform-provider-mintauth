package client

import (
	"context"
	"net/http"
	"net/url"
)

// ResolveRealm looks up a realm by its unique name.
func (c *Client) ResolveRealm(ctx context.Context, name string) (*Realm, error) {
	var resp realmEnvelope
	query := url.Values{}
	query.Set("name", name)
	if err := c.do(ctx, http.MethodGet, "/v1/realms:resolve?"+query.Encode(), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Realm, nil
}
