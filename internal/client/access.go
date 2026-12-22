package client

import (
	"context"
	"net/http"
	"net/url"
)

// AccessGrant is one row of the authorization ACL: a relation on an object
// granted to a subject.
type AccessGrant struct {
	SubjectKRN string `json:"subject_krn,omitempty"`
	Relation   string `json:"relation,omitempty"`
	ObjectKRN  string `json:"object_krn,omitempty"`
	Deleted    bool   `json:"deleted,omitempty"`
}

type listAccessGrantsResponse struct {
	Grants []AccessGrant `json:"grants"`
}

type accessMutationRequest struct {
	ObjectKRN   string   `json:"object_krn"`
	Relation    string   `json:"relation"`
	SubjectKRNs []string `json:"subject_krns"`
}

// ListAccessGrants returns live grants for an object.
func (c *Client) ListAccessGrants(ctx context.Context, objectKRN string) ([]AccessGrant, error) {
	query := url.Values{}
	query.Set("object_krn", objectKRN)
	var resp listAccessGrantsResponse
	path := "/v1/access/grants?" + query.Encode()
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Grants, nil
}

// GrantAccess grants a relation on an object to the given subjects.
func (c *Client) GrantAccess(ctx context.Context, objectKRN, relation string, subjectKRNs []string) error {
	body := accessMutationRequest{
		ObjectKRN:   objectKRN,
		Relation:    relation,
		SubjectKRNs: subjectKRNs,
	}
	return c.do(ctx, http.MethodPost, "/v1/access/grants", body, nil)
}

// RevokeAccess revokes a relation on an object from the given subjects.
func (c *Client) RevokeAccess(ctx context.Context, objectKRN, relation string, subjectKRNs []string) error {
	body := accessMutationRequest{
		ObjectKRN:   objectKRN,
		Relation:    relation,
		SubjectKRNs: subjectKRNs,
	}
	return c.do(ctx, http.MethodPost, "/v1/access/grants/revoke", body, nil)
}
