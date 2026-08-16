package model

import "time"

// Archive 表示档案实体
type Archive struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// LoanStatus 表示借阅记录状态
type LoanStatus string

const (
	LoanStatusActive   LoanStatus = "active"
	LoanStatusReturned LoanStatus = "returned"
)

// LoanRecord 表示借阅记录实体
type LoanRecord struct {
	LoanID     string     `json:"loan_id"`
	ArchiveID  string     `json:"archive_id"`
	Borrower   string     `json:"borrower"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	Status     LoanStatus `json:"status"`
}
