package handlers

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

// MockPayDayRepo implements PayDayRepo for tests.
type MockPayDayRepo struct {
	ShowFn        func(ctx context.Context, id string) (domain.PayDay, error)
	GetDepositsFn func(ctx context.Context, payDayID string) ([]struct {
		domain.PayDayDeposit
		LineItemName string
	}, error)
	IndexFn  func(ctx context.Context) ([]domain.PayDay, error)
	InsertFn func(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error)
	UpdateFn func(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error)
}

func (m *MockPayDayRepo) Index(ctx context.Context) ([]domain.PayDay, error) { return m.IndexFn(ctx) }
func (m *MockPayDayRepo) Show(ctx context.Context, id string) (domain.PayDay, error) {
	return m.ShowFn(ctx, id)
}
func (m *MockPayDayRepo) GetDeposits(ctx context.Context, id string) ([]struct {
	domain.PayDayDeposit
	LineItemName string
}, error) {
	return m.GetDepositsFn(ctx, id)
}

func (m *MockPayDayRepo) Insert(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error) {
	if m.InsertFn != nil {
		return m.InsertFn(ctx, req)
	}
	return nil, nil
}

func (m *MockPayDayRepo) Update(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error) {
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, req, id)
	}
	return nil, nil
}

func TestGetPaidHandler_NoDepositsRedirect(t *testing.T) {
	tmpl := &template.Template{}
	mockRepo := &MockPayDayRepo{
		ShowFn: func(ctx context.Context, id string) (domain.PayDay, error) {
			return domain.PayDay{ID: id, Name: "TestPD"}, nil
		},
		GetDepositsFn: func(ctx context.Context, id string) ([]struct {
			domain.PayDayDeposit
			LineItemName string
		}, error) {
			return []struct {
				domain.PayDayDeposit
				LineItemName string
			}{}, nil // no deposits
		},
		IndexFn: func(ctx context.Context) ([]domain.PayDay, error) { return nil, nil },
	}

	// Use nil TransactionRepository because no deposits will be processed.
	req := httptest.NewRequest("GET", "/pay-days/123/get-paid", nil)
	// Set chi URL param
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
	w := httptest.NewRecorder()

	getPaidHandler(w, req, tmpl, mockRepo, nil)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/transactions" {
		t.Fatalf("expected redirect to '/', got %s", loc)
	}
}

// Mock TransactionRepository that records created transaction
type mockTxnRepo2 struct {
	createdTx    *domain.Transaction
	createCalled bool
}

func (m *mockTxnRepo2) Index(page int) ([]domain.Transaction, error) { return nil, nil }
func (m *mockTxnRepo2) GetAll() ([]domain.Transaction, error)        { return nil, nil }
func (m *mockTxnRepo2) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	m.createdTx = &tx
	m.createCalled = true
	return "new-id", nil
}
func (m *mockTxnRepo2) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	bal := 0.0
	return domain.LineItem{ID: id, Name: "TestItem", Balance: &bal}, nil
}
func (m *mockTxnRepo2) UpdateLineItemBalance(ctx context.Context, id string, bal float64) error {
	return nil
}
func (m *mockTxnRepo2) Show(ctx context.Context, id string) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}
func (m *mockTxnRepo2) Update(ctx context.Context, tx domain.Transaction) error { return nil }
func (m *mockTxnRepo2) DeleteByID(ctx context.Context, id string) error         { return nil }
func (m *mockTxnRepo2) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	return nil, nil
}

func TestGetPaidHandler_WithDepositsReconciled(t *testing.T) {
	tmpl := &template.Template{}
	// Mock PayDayRepo returning one deposit
	mockRepo := &MockPayDayRepo{
		ShowFn: func(ctx context.Context, id string) (domain.PayDay, error) {
			return domain.PayDay{ID: id, Name: "TestPD"}, nil
		},
		GetDepositsFn: func(ctx context.Context, id string) ([]struct {
			domain.PayDayDeposit
			LineItemName string
		}, error) {
			return []struct {
				domain.PayDayDeposit
				LineItemName string
			}{{
				PayDayDeposit: domain.PayDayDeposit{Amount: 5.0, LineItemID: "li1"},
				LineItemName:  "TestItem",
			}}, nil
		},
		IndexFn: func(ctx context.Context) ([]domain.PayDay, error) { return nil, nil },
	}

	mockTxRepo := &mockTxnRepo2{}

	req := httptest.NewRequest("GET", "/pay-days/123/get-paid", nil)
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", "123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
	w := httptest.NewRecorder()

	getPaidHandler(w, req, tmpl, mockRepo, mockTxRepo)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/transactions" {
		t.Fatalf("expected redirect to '/transactions', got %s", loc)
	}
	if !mockTxRepo.createCalled {
		t.Fatalf("transaction repository Create not called")
	}
	if mockTxRepo.createdTx == nil {
		t.Fatalf("created transaction is nil")
	}
	if !mockTxRepo.createdTx.Reconciled {
		t.Fatalf("expected transaction.Reconciled to be true")
	}
}
