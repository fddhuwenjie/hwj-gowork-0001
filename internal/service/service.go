package service

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"archive-loan-service/internal/model"
	"archive-loan-service/internal/store"
)

var (
	ErrArchiveAlreadyExists          = errors.New("档案已存在")
	ErrArchiveNotFound               = errors.New("档案不存在")
	ErrArchiveAlreadyBorrowed        = errors.New("档案已有未归还借阅记录，不能再次借出")
	ErrLoanNotFound                  = errors.New("借阅记录不存在")
	ErrLoanAlreadyReturned           = errors.New("借阅记录已归还或状态不正确")
	ErrLoanIDOrArchiveIDRequired     = errors.New("必须提供 loan_id 或 archive_id 之一")
)

// Service 业务逻辑服务
type Service struct {
	store      store.Store
	loanIDSeq atomic.Uint64
}

// NewService 创建服务实例
func NewService(s store.Store) *Service {
	return &Service{store: s}
}

// RegisterArchive 登记档案
func (s *Service) RegisterArchive(id, name string) (model.Archive, error) {
	if id == "" || name == "" {
		return model.Archive{}, errors.New("档案 ID 和名称不能为空")
	}
	archive := model.Archive{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.CreateArchive(archive); err != nil {
		return model.Archive{}, ErrArchiveAlreadyExists
	}
	return archive, nil
}

// BorrowArchive 创建借阅记录
func (s *Service) BorrowArchive(archiveID, borrower string) (model.LoanRecord, error) {
	if archiveID == "" || borrower == "" {
		return model.LoanRecord{}, errors.New("archive_id 和 borrower 不能为空")
	}
	// 检查档案是否存在
	if _, err := s.store.GetArchive(archiveID); err != nil {
		return model.LoanRecord{}, ErrArchiveNotFound
	}
	// 检查该档案是否已有未归还借阅记录
	if _, err := s.store.GetActiveLoanByArchiveID(archiveID); err == nil {
		return model.LoanRecord{}, ErrArchiveAlreadyBorrowed
	} else if !errors.Is(err, store.ErrLoanNotFound) {
		return model.LoanRecord{}, err
	}

	now := time.Now().UTC()
	sequence := s.loanIDSeq.Add(1)
	record := model.LoanRecord{
		LoanID:     fmt.Sprintf("L%d-%d", now.UnixNano(), sequence),
		ArchiveID:  archiveID,
		Borrower:   borrower,
		BorrowedAt: now,
		Status:     model.LoanStatusActive,
	}
	if err := s.store.CreateLoan(record); err != nil {
		return model.LoanRecord{}, err
	}
	return record, nil
}

// ReturnLoan 归还借阅记录，支持 loan_id 或 archive_id
func (s *Service) ReturnLoan(loanID, archiveID string) (model.LoanRecord, error) {
	if loanID == "" && archiveID == "" {
		return model.LoanRecord{}, ErrLoanIDOrArchiveIDRequired
	}

	var targetLoanID string
	if loanID != "" {
		targetLoanID = loanID
	} else {
		// 按 archive_id 查找当前未归还记录
		record, err := s.store.GetActiveLoanByArchiveID(archiveID)
		if err != nil {
			if errors.Is(err, store.ErrLoanNotFound) {
				return model.LoanRecord{}, ErrLoanNotFound
			}
			return model.LoanRecord{}, err
		}
		targetLoanID = record.LoanID
	}

	returnedAt := time.Now().UTC()
	record, err := s.store.UpdateLoanReturned(targetLoanID, returnedAt)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrLoanNotFound):
			return model.LoanRecord{}, ErrLoanNotFound
		case errors.Is(err, store.ErrLoanAlreadyReturned):
			return model.LoanRecord{}, ErrLoanAlreadyReturned
		default:
			return model.LoanRecord{}, err
		}
	}
	return record, nil
}

// ListActiveLoansByBorrower 查询指定借阅人的未归还记录列表
func (s *Service) ListActiveLoansByBorrower(borrower string) ([]model.LoanRecord, error) {
	if borrower == "" {
		return nil, errors.New("borrower 不能为空")
	}
	return s.store.ListActiveLoansByBorrower(borrower)
}
