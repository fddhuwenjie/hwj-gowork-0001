package store

import (
	"errors"
	"sync"
	"time"

	"archive-loan-service/internal/model"
)

var (
	ErrArchiveNotFound     = errors.New("档案不存在")
	ErrLoanNotFound        = errors.New("借阅记录不存在")
	ErrLoanAlreadyReturned = errors.New("借阅记录已归还")
)

// Store 定义存储接口
type Store interface {
	CreateArchive(archive model.Archive) error
	GetArchive(id string) (model.Archive, error)
	CreateLoan(record model.LoanRecord) error
	GetLoanByID(loanID string) (model.LoanRecord, error)
	GetActiveLoanByArchiveID(archiveID string) (model.LoanRecord, error)
	UpdateLoanReturned(loanID string, returnedAt time.Time) (model.LoanRecord, error)
	ListActiveLoansByBorrower(borrower string) ([]model.LoanRecord, error)
}

// MemoryStore 内存存储实现
type MemoryStore struct {
	mu       sync.RWMutex
	archives map[string]model.Archive
	loans    map[string]model.LoanRecord
}

// NewMemoryStore 创建内存存储实例
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		archives: make(map[string]model.Archive),
		loans:    make(map[string]model.LoanRecord),
	}
}

func (s *MemoryStore) CreateArchive(archive model.Archive) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.archives[archive.ID]; exists {
		return errors.New("档案已存在")
	}
	s.archives[archive.ID] = archive
	return nil
}

func (s *MemoryStore) GetArchive(id string) (model.Archive, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	archive, ok := s.archives[id]
	if !ok {
		return model.Archive{}, ErrArchiveNotFound
	}
	return archive, nil
}

func (s *MemoryStore) CreateLoan(record model.LoanRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.loans[record.LoanID]; exists {
		return errors.New("借阅记录ID已存在")
	}
	s.loans[record.LoanID] = record
	return nil
}

func (s *MemoryStore) GetLoanByID(loanID string) (model.LoanRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.loans[loanID]
	if !ok {
		return model.LoanRecord{}, ErrLoanNotFound
	}
	return record, nil
}

func (s *MemoryStore) GetActiveLoanByArchiveID(archiveID string) (model.LoanRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, record := range s.loans {
		if record.ArchiveID == archiveID && record.Status == model.LoanStatusActive {
			return record, nil
		}
	}
	return model.LoanRecord{}, ErrLoanNotFound
}

func (s *MemoryStore) UpdateLoanReturned(loanID string, returnedAt time.Time) (model.LoanRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.loans[loanID]
	if !ok {
		return model.LoanRecord{}, ErrLoanNotFound
	}
	// 校验归还状态：已归还的记录不允许重复归还
	if record.Status == model.LoanStatusReturned {
		return model.LoanRecord{}, ErrLoanAlreadyReturned
	}
	record.Status = model.LoanStatusReturned
	record.ReturnedAt = &returnedAt
	s.loans[loanID] = record
	return record, nil
}

func (s *MemoryStore) ListActiveLoansByBorrower(borrower string) ([]model.LoanRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []model.LoanRecord
	for _, record := range s.loans {
		if record.Borrower == borrower && record.Status == model.LoanStatusActive {
			result = append(result, record)
		}
	}
	return result, nil
}
