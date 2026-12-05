package handlers

import (
    "bytes"
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "html/template"
    "fmt"

    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// mockRepo already defined in accounts_test.go; reuse it.

func TestAccountsNewHandler(t *testing.T) {
    // Parse templates
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
    tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("failed to parse templates: %v", err)
    }
    handler := NewAccountsHandler(&mockRepo{}, tmpl)
    r := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/new", nil)
    handler.Router().ServeHTTP(r, req)
    if r.Code != http.StatusOK {
        t.Fatalf("expected status 200, got %d", r.Code)
    }
    body := r.Body.String()
    if !bytes.Contains([]byte(body), []byte("<form")) || !bytes.Contains([]byte(body), []byte("action=\"/accounts\"")) {
        t.Fatalf("response does not contain expected form: %s", body)
    }
}

func TestAccountsCreateHandler(t *testing.T) {
    insertCalled := false
    repo := &mockRepo{InsertFn: func(ctx context.Context, a domain.Account) (string, error) {
        insertCalled = true
        if a.Name != "Test Account" {
            return "", fmt.Errorf("unexpected name: %s", a.Name)
        }
        return "new-id", nil
    }}
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
    tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("failed to parse templates: %v", err)
    }
    handler := NewAccountsHandler(repo, tmpl)
    r := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("name=Test+Account"))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    handler.Router().ServeHTTP(r, req)
    if !insertCalled {
        t.Fatalf("Insert was not called")
    }
    if r.Code != http.StatusSeeOther {
        t.Fatalf("expected status 303, got %d", r.Code)
    }
    if loc := r.Header().Get("Location"); loc != "/" {
        t.Fatalf("expected redirect to '/', got %s", loc)
    }
}

func TestAccountsCreateMissingName(t *testing.T) {
    repo := &mockRepo{InsertFn: func(ctx context.Context, a domain.Account) (string, error) {
        return "", nil
    }}
    funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
    tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
    if err != nil {
        t.Fatalf("failed to parse templates: %v", err)
    }
    handler := NewAccountsHandler(repo, tmpl)
    r := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    handler.Router().ServeHTTP(r, req)
    if r.Code != http.StatusBadRequest {
        t.Fatalf("expected status 400, got %d", r.Code)
    }
}
