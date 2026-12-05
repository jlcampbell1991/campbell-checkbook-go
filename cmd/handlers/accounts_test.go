package handlers

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type mockRepo struct {
	destroyCalled bool
	InsertFn      func(ctx context.Context, a domain.Account) (string, error)
}

func (m *mockRepo) Index(ctx context.Context) ([]domain.Account, error) {
	bal := 100.0
	bud := 200.0
	acct := domain.Account{
		ID:      "1",
		Name:    "Test Account",
		Balance: &bal,
		Budget:  &bud,
		LineItems: []domain.LineItem{{
			ID:        "li1",
			Name:      "Item 1",
			Balance:   &bal,
			Budget:    &bud,
			Active:    true,
			AccountID: "1",
		}},
	}
	return []domain.Account{acct}, nil
}

func (m *mockRepo) Show(ctx context.Context, id string) (domain.Account, error) {
	accounts, err := m.Index(ctx)
	if err != nil || len(accounts) == 0 {
		return domain.Account{}, err
	}
	return accounts[0], nil
}

func (m *mockRepo) GetTransactions(ctx context.Context, id string, page int) ([]domain.Transaction, error) {
	amt := 50.0
	return []domain.Transaction{{
		ID:              "tx1",
		Memo:            "Test Memo",
		Amount:          amt,
		Date:            time.Now(),
		Category:        "deposit",
		LineItemID:      "li1",
		LineItem:        "Item 1",
		LineItemBalance: amt,
	}}, nil
}

func (m *mockRepo) GetDislocated(ctx context.Context, id string) ([]domain.Transaction, error) {
	withdraw := 20.0
	deposit := 30.0
	return []domain.Transaction{{
		ID: "dl1", Category: "withdrawal", Amount: withdraw,
	}, {
		ID: "dl2", Category: "deposit", Amount: deposit,
	}}, nil
}

func (m *mockRepo) Destroy(ctx context.Context, id string) error {
	m.destroyCalled = true
	return nil
}

func (m *mockRepo) Insert(ctx context.Context, a domain.Account) (string, error) {
	if m.InsertFn == nil {
		return "", fmt.Errorf("Insert not implemented in mock")
	}
	return m.InsertFn(ctx, a)
}

func TestAccountsIndexHandler(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	handler := NewAccountsHandler(&mockRepo{}, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", r.Code)
	}
	body := r.Body.String()
	if !bytes.Contains([]byte(body), []byte("Test Account")) {
		t.Fatalf("response does not contain account name: %s", body)
	}
	if !bytes.Contains([]byte(body), []byte("Item 1")) {
		t.Fatalf("response does not contain line item name: %s", body)
	}
}

func TestAccountsShowHandler(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	repo := &mockRepo{}
	handler := NewAccountsHandler(repo, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", r.Code)
	}
	body := r.Body.String()
	if !bytes.Contains([]byte(body), []byte("Test Account")) {
		t.Fatalf("response missing account name")
	}
	if !bytes.Contains([]byte(body), []byte("Item 1")) {
		t.Fatalf("response missing line item")
	}
	if !bytes.Contains([]byte(body), []byte("Test Memo")) {
		t.Fatalf("response missing transaction memo")
	}
	if !bytes.Contains([]byte(body), []byte("$10.00")) {
		t.Fatalf("response missing correct dlTotal: %s", body)
	}
	if !bytes.Contains([]byte(body), []byte("page=1")) {
		t.Fatalf("response missing next page link")
	}
}

func TestAccountsDeleteHandler(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	repo := &mockRepo{}
	handler := NewAccountsHandler(repo, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/accounts/1/delete", nil)
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusSeeOther && r.Code != http.StatusFound {
		t.Fatalf("expected redirect status, got %d", r.Code)
	}
	if loc := r.Header().Get("Location"); loc != "/" {
		t.Fatalf("expected redirect to '/', got %s", loc)
	}
	if !repo.destroyCalled {
		t.Fatalf("destroy was not called on repository")
	}
}

func TestAccountsNewHandler(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	repo := &mockRepo{}
	handler := NewAccountsHandler(repo, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/accounts/new", nil)
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", r.Code)
	}
	body := r.Body.String()
	if !bytes.Contains([]byte(body), []byte("<form")) {
		t.Fatalf("response does not contain form tag: %s", body)
	}
	if !bytes.Contains([]byte(body), []byte("action=\"/accounts\"")) {
		t.Fatalf("form action is not set to /accounts: %s", body)
	}
}

func TestAccountsCreateHandler(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	repo := &mockRepo{InsertFn: func(ctx context.Context, a domain.Account) (string, error) {
		if a.Name != "Test Account" {
			t.Fatalf("unexpected account name: %s", a.Name)
		}
		return "new-id", nil
	}}
	handler := NewAccountsHandler(repo, tmpl)
	r := httptest.NewRecorder()
	form := "name=Test+Account"
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status 303, got %d", r.Code)
	}
	if loc := r.Header().Get("Location"); loc != "/" {
		t.Fatalf("expected redirect to '/', got %s", loc)
	}
}

func TestAccountsCreateHandlerMissingName(t *testing.T) {
	funcMap := template.FuncMap{"Format": domain.Format, "IsWithdrawal": domain.IsWithdrawal, "Value": domain.Value, "DateFormat": domain.DateFormat, "Number": domain.Number}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("../../views/**/*.tmpl")
	if err != nil {
		t.Fatalf("failed to parse templates: %v", err)
	}
	repo := &mockRepo{}
	handler := NewAccountsHandler(repo, tmpl)
	r := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.Router().ServeHTTP(r, req)
	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", r.Code)
	}
}
