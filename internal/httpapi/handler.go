package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"archive-loan-service/internal/service"
)

// Handler HTTP 处理器
type Handler struct {
	svc *service.Service
}

// NewHandler 创建 HTTP 处理器
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/archives", h.handleArchives)
	mux.HandleFunc("/loans", h.handleLoans)
	mux.HandleFunc("/loans/return", h.handleReturnLoan)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (h *Handler) handleArchives(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}

	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	archive, err := h.svc.RegisterArchive(req.ID, req.Name)
	if err != nil {
		if errors.Is(err, service.ErrArchiveAlreadyExists) {
			writeError(w, http.StatusConflict, err)
		} else {
			writeError(w, http.StatusBadRequest, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, archive)
}

func (h *Handler) handleLoans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ArchiveID string `json:"archive_id"`
			Borrower  string `json:"borrower"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		record, err := h.svc.BorrowArchive(req.ArchiveID, req.Borrower)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrArchiveNotFound):
				writeError(w, http.StatusNotFound, err)
			case errors.Is(err, service.ErrArchiveAlreadyBorrowed):
				writeError(w, http.StatusConflict, err)
			default:
				writeError(w, http.StatusBadRequest, err)
			}
			return
		}
		writeJSON(w, http.StatusCreated, record)

	case http.MethodGet:
		borrower := r.URL.Query().Get("borrower")
		if borrower == "" {
			writeError(w, http.StatusBadRequest, errors.New("borrower 参数不能为空"))
			return
		}
		records, err := h.svc.ListActiveLoansByBorrower(borrower)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, records)

	default:
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
	}
}

func (h *Handler) handleReturnLoan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}

	var req struct {
		LoanID    string `json:"loan_id"`
		ArchiveID string `json:"archive_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	record, err := h.svc.ReturnLoan(req.LoanID, req.ArchiveID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrLoanIDOrArchiveIDRequired):
			writeError(w, http.StatusBadRequest, err)
		case errors.Is(err, service.ErrLoanNotFound):
			writeError(w, http.StatusNotFound, err)
		case errors.Is(err, service.ErrLoanAlreadyReturned):
			writeError(w, http.StatusConflict, err)
		default:
			writeError(w, http.StatusBadRequest, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, record)
}
