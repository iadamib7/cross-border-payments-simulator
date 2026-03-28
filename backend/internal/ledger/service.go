package ledger

import (
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"crossborder/backend/internal/domain"
	"crossborder/backend/internal/fx"
	"crossborder/backend/internal/storage"
)

type Service struct {
	store *storage.MemoryStore
	fx    *fx.Engine
}

func NewService(store *storage.MemoryStore, fxEngine *fx.Engine) *Service {
	return &Service{store: store, fx: fxEngine}
}

func (s *Service) SeedDemoData() {
	now := time.Now().UTC()
	insts := []domain.Institution{
		{ID: "bank-us", Name: "Atlas Bank US", Country: "US", Type: "BANK", Created: now},
		{ID: "wallet-gh", Name: "Akwa Wallet Ghana", Country: "GH", Type: "WALLET", Created: now},
		{ID: "bank-uk", Name: "Sterling Bank UK", Country: "GB", Type: "BANK", Created: now},
	}
	for _, i := range insts {
		s.store.UpsertInstitution(i)
	}
	accounts := []domain.Account{
		{ID: "acct-alex-usd", InstitutionID: "bank-us", Owner: "Alexander", Balances: map[string]float64{"USD": 5200}, Created: now},
		{ID: "acct-ama-ghs", InstitutionID: "wallet-gh", Owner: "Ama", Balances: map[string]float64{"GHS": 22000}, Created: now},
		{ID: "acct-kofi-gbp", InstitutionID: "bank-uk", Owner: "Kofi", Balances: map[string]float64{"GBP": 1800}, Created: now},
	}
	for _, a := range accounts {
		s.store.UpsertAccount(a)
	}
}

func (s *Service) ListInstitutions() []domain.Institution { return s.store.ListInstitutions() }
func (s *Service) ListAccounts() []domain.Account         { return s.store.ListAccounts() }
func (s *Service) ListTransfers() []domain.Transfer       { return s.store.ListTransfers() }
func (s *Service) ListEntries() []domain.LedgerEntry      { return s.store.ListEntries() }

func (s *Service) Quote(from, to string) (domain.FXQuote, error) {
	return s.fx.Quote(from, to)
}

func (s *Service) Metrics() domain.DashboardMetrics {
	transfers := s.store.ListTransfers()
	metrics := domain.DashboardMetrics{
		Institutions:    len(s.store.ListInstitutions()),
		Accounts:        len(s.store.ListAccounts()),
		Transfers:       len(transfers),
		StatusBreakdown: map[domain.PaymentStatus]int{},
	}
	for _, t := range transfers {
		metrics.StatusBreakdown[t.Status]++
		if t.Status == domain.StatusCompleted {
			usdAmount := t.DestinationAmount
			if strings.ToUpper(t.DestinationCurrency) != "USD" {
				quote, err := s.fx.Quote(t.DestinationCurrency, "USD")
				if err == nil {
					usdAmount = t.DestinationAmount * quote.Rate
				}
			}
			metrics.SettledVolumeUSD += usdAmount
		}
		if t.Status == domain.StatusFailed {
			metrics.FailedTransfers++
		}
	}
	metrics.SettledVolumeUSD = math.Round(metrics.SettledVolumeUSD*100) / 100
	return metrics
}

func (s *Service) CreateTransfer(req domain.TransferRequest) (domain.Transfer, error) {
	quote, err := s.fx.Quote(req.SourceCurrency, req.DestinationCurrency)
	if err != nil {
		return domain.Transfer{}, err
	}

	fee := math.Max(1.25, req.Amount*0.012)
	route := chooseRoute(req.RoutePreference, req.SourceCurrency, req.DestinationCurrency)
	destinationAmount := math.Round((req.Amount-fee)*quote.Rate*100) / 100
	now := time.Now().UTC()
	transfer := domain.Transfer{
		ID:                   uuid.NewString(),
		SourceAccountID:      req.SourceAccountID,
		DestinationAccountID: req.DestinationAccountID,
		SourceCurrency:       strings.ToUpper(req.SourceCurrency),
		DestinationCurrency:  strings.ToUpper(req.DestinationCurrency),
		SourceAmount:         req.Amount,
		DestinationAmount:    destinationAmount,
		FXRate:               quote.Rate,
		Route:                route,
		Fee:                  math.Round(fee*100) / 100,
		Status:               domain.StatusPending,
		Created:              now,
		Updated:              now,
	}
	s.store.SaveTransfer(transfer)

	if err := s.store.ApplyBalanceDelta(transfer.SourceAccountID, transfer.SourceCurrency, -transfer.SourceAmount); err != nil {
		transfer.Status = domain.StatusFailed
		transfer.FailureReason = err.Error()
		transfer.Updated = time.Now().UTC()
		_ = s.store.UpdateTransfer(transfer)
		return transfer, nil
	}

	transfer.Status = domain.StatusSettling
	transfer.Updated = time.Now().UTC()
	_ = s.store.UpdateTransfer(transfer)
	s.store.AppendEntry(domain.LedgerEntry{ID: uuid.NewString(), TransferID: transfer.ID, AccountID: transfer.SourceAccountID, Currency: transfer.SourceCurrency, Delta: -transfer.SourceAmount, Description: "debit source account", Created: time.Now().UTC()})

	if err := s.store.ApplyBalanceDelta(transfer.DestinationAccountID, transfer.DestinationCurrency, transfer.DestinationAmount); err != nil {
		transfer.Status = domain.StatusFailed
		transfer.FailureReason = err.Error()
		transfer.Updated = time.Now().UTC()
		_ = s.store.UpdateTransfer(transfer)
		return transfer, nil
	}

	s.store.AppendEntry(domain.LedgerEntry{ID: uuid.NewString(), TransferID: transfer.ID, AccountID: transfer.DestinationAccountID, Currency: transfer.DestinationCurrency, Delta: transfer.DestinationAmount, Description: "credit destination account", Created: time.Now().UTC()})
	transfer.Status = domain.StatusCompleted
	transfer.Updated = time.Now().UTC()
	_ = s.store.UpdateTransfer(transfer)
	return transfer, nil
}

func chooseRoute(preference, src, dst string) string {
	if preference == "fastest" {
		return "SWIFT_PRIORITY"
	}
	if preference == "cheapest" {
		return "LOCAL_PARTNER_RAIL"
	}
	if strings.ToUpper(src) == strings.ToUpper(dst) {
		return "INTERNAL_LEDGER"
	}
	return "SMART_ROUTER"
}
