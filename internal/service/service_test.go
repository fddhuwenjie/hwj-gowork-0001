package service

import (
	"errors"
	"testing"

	"archive-loan-service/internal/store"
)

func setupService() *Service {
	memStore := store.NewMemoryStore()
	return NewService(memStore)
}

func TestBorrowArchive_Success(t *testing.T) {
	svc := setupService()

	// 登记档案
	_, err := svc.RegisterArchive("A001", "测试档案")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	// 创建借阅记录
	record, err := svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("创建借阅记录失败: %v", err)
	}
	if record.Status != "active" {
		t.Errorf("期望状态为 active，实际 %s", record.Status)
	}
}

func TestBorrowArchive_DuplicateActiveLoan(t *testing.T) {
	svc := setupService()

	_, err := svc.RegisterArchive("A001", "测试档案")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	_, err = svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("首次借阅失败: %v", err)
	}

	// 再次借阅同一档案，应失败
	_, err = svc.BorrowArchive("A001", "李四")
	if !errors.Is(err, ErrArchiveAlreadyBorrowed) {
		t.Fatalf("期望错误 ErrArchiveAlreadyBorrowed，实际: %v", err)
	}
}

func TestBorrowArchive_ArchiveNotFound(t *testing.T) {
	svc := setupService()

	_, err := svc.BorrowArchive("A404", "张三")
	if !errors.Is(err, ErrArchiveNotFound) {
		t.Fatalf("期望错误 ErrArchiveNotFound，实际: %v", err)
	}
}

func TestReturnLoan_ByLoanID(t *testing.T) {
	svc := setupService()

	_, err := svc.RegisterArchive("A001", "测试档案")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	loan, err := svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("创建借阅记录失败: %v", err)
	}

	returned, err := svc.ReturnLoan(loan.LoanID, "")
	if err != nil {
		t.Fatalf("归还失败: %v", err)
	}
	if returned.Status != "returned" {
		t.Errorf("期望状态为 returned，实际 %s", returned.Status)
	}
	if returned.ReturnedAt == nil {
		t.Error("归还时间不应为空")
	}
}

func TestReturnLoan_ByArchiveID(t *testing.T) {
	svc := setupService()

	_, err := svc.RegisterArchive("A001", "测试档案")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	_, err = svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("创建借阅记录失败: %v", err)
	}

	returned, err := svc.ReturnLoan("", "A001")
	if err != nil {
		t.Fatalf("归还失败: %v", err)
	}
	if returned.Status != "returned" {
		t.Errorf("期望状态为 returned，实际 %s", returned.Status)
	}
}

func TestReturnLoan_AlreadyReturned(t *testing.T) {
	svc := setupService()

	_, err := svc.RegisterArchive("A001", "测试档案")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	loan, err := svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("创建借阅记录失败: %v", err)
	}

	_, err = svc.ReturnLoan(loan.LoanID, "")
	if err != nil {
		t.Fatalf("首次归还失败: %v", err)
	}

	// 再次归还应失败
	_, err = svc.ReturnLoan(loan.LoanID, "")
	if !errors.Is(err, ErrLoanAlreadyReturned) {
		t.Fatalf("期望错误 ErrLoanAlreadyReturned，实际: %v", err)
	}
}

func TestListActiveLoansByBorrower(t *testing.T) {
	svc := setupService()

	_, err := svc.RegisterArchive("A001", "档案一")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}
	_, err = svc.RegisterArchive("A002", "档案二")
	if err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	// 张三借阅两份档案，均未归还
	_, err = svc.BorrowArchive("A001", "张三")
	if err != nil {
		t.Fatalf("借阅 A001 失败: %v", err)
	}
	_, err = svc.BorrowArchive("A002", "张三")
	if err != nil {
		t.Fatalf("借阅 A002 失败: %v", err)
	}

	// 李四借阅一份档案
	_, err = svc.BorrowArchive("A001", "李四")
	if err == nil {
		t.Fatal("李四不应能借阅 A001，因为已被张三借走")
	}

	records, err := svc.ListActiveLoansByBorrower("张三")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("期望 2 条未归还记录，实际 %d", len(records))
	}

	// 归还一份后再次查询
	_, err = svc.ReturnLoan(records[0].LoanID, "")
	if err != nil {
		t.Fatalf("归还失败: %v", err)
	}
	records, err = svc.ListActiveLoansByBorrower("张三")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("期望 1 条未归还记录，实际 %d", len(records))
	}
}
