package config

import "webtyp.com/model"

// TokenRequest es el cuerpo de POST /api/token.
type TokenRequest struct {
	SubjectToken string
}

func (t *TokenRequest) IsNil() bool { return t == nil }
func (t *TokenRequest) EncodeFields(w model.FieldWriter) {
	w.String("subject_token", t.SubjectToken)
}
func (t *TokenRequest) DecodeFields(r model.FieldReader) {
	t.SubjectToken, _ = r.String("subject_token")
}

// TokenResponse es la respuesta de POST /api/token.
type TokenResponse struct {
	Token  string
	Email  string
	Name   string
	Avatar string
}

func (t *TokenResponse) IsNil() bool { return t == nil }
func (t *TokenResponse) EncodeFields(w model.FieldWriter) {
	w.String("token", t.Token)
	w.String("email", t.Email)
	w.String("name", t.Name)
	w.String("avatar", t.Avatar)
}
func (t *TokenResponse) DecodeFields(r model.FieldReader) {
	t.Token, _ = r.String("token")
	t.Email, _ = r.String("email")
	t.Name, _ = r.String("name")
	t.Avatar, _ = r.String("avatar")
}

// ResolveUserRequest es el cuerpo de POST /api/users/resolve.
type ResolveUserRequest struct {
	Email string
	Name  string
}

func (r *ResolveUserRequest) IsNil() bool { return r == nil }
func (r *ResolveUserRequest) EncodeFields(w model.FieldWriter) {
	w.String("email", r.Email)
	w.String("name", r.Name)
}
func (r *ResolveUserRequest) DecodeFields(fr model.FieldReader) {
	r.Email, _ = fr.String("email")
	r.Name, _ = fr.String("name")
}

// ResolveUserResponse es la respuesta de POST /api/users/resolve.
type ResolveUserResponse struct {
	Sub string
}

func (r *ResolveUserResponse) IsNil() bool { return r == nil }
func (r *ResolveUserResponse) EncodeFields(w model.FieldWriter) {
	w.String("sub", r.Sub)
}
func (r *ResolveUserResponse) DecodeFields(fr model.FieldReader) {
	r.Sub, _ = fr.String("sub")
}

// AssignRoleRequest es el cuerpo de POST /api/roles/assign.
type AssignRoleRequest struct {
	UserID   string
	RoleCode string
}

func (r *AssignRoleRequest) IsNil() bool { return r == nil }
func (r *AssignRoleRequest) EncodeFields(w model.FieldWriter) {
	w.String("user_id", r.UserID)
	w.String("role_code", r.RoleCode)
}
func (r *AssignRoleRequest) DecodeFields(fr model.FieldReader) {
	r.UserID, _ = fr.String("user_id")
	r.RoleCode, _ = fr.String("role_code")
}

type AssignRoleResponse struct{}

func (r *AssignRoleResponse) IsNil() bool                       { return r == nil }
func (r *AssignRoleResponse) EncodeFields(w model.FieldWriter)  {}
func (r *AssignRoleResponse) DecodeFields(fr model.FieldReader) {}
