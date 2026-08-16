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

// TestReproduceDuplicateBorrow 复现同一档案被重复借出的异常行为：
// 当档案已有未归还借阅时，再次借阅同一档案应被拒绝（返回 ErrArchiveAlreadyBorrowed），
// 且查询未归还记录时该档案不应出现多条 active 记录。
func TestReproduceDuplicateBorrow(t *testing.T) {
	svc := setupService()

	if _, err := svc.RegisterArchive("A001", "测试档案"); err != nil {
		t.Fatalf("登记档案失败: %v", err)
	}

	// 首次借阅 A001
	if _, err := svc.BorrowArchive("A001", "张三"); err != nil {
		t.Fatalf("首次借阅失败: %v", err)
	}

	// A001 未归还，再次借阅同一档案应被拒绝 —— 异常行为复现点
	_, err := svc.BorrowArchive("A001", "张三")
	if !errors.Is(err, ErrArchiveAlreadyBorrowed) {
		t.Fatalf("期望重复借阅返回 ErrArchiveAlreadyBorrowed，实际: %v（同一档案被重复借出）", err)
	}

	// 查询未归还记录：A001 只应有一条 active 记录，不应出现重复借出
	records, err := svc.ListActiveLoansByBorrower("张三")
	if err != nil {
		t.Fatalf("查询未归还记录失败: %v", err)
	}
	activeForA001 := 0
	for _, r := range records {
		if r.ArchiveID == "A001" {
			activeForA001++
		}
	}
	if activeForA001 != 1 {
		t.Fatalf("期望 A001 仅有 1 条未归还记录，实际 %d（存在重复借出）", activeForA001)
	}
}
