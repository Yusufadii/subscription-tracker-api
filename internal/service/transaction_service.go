package service

import (
	"SubscriptionTracker/internal/model"
	"SubscriptionTracker/internal/repository"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TransactionService interface {
	CreateCategory(userID uint, name string) (*model.Category, error)
	GetCategories(userID uint) ([]model.Category, error)
	DeleteCategory(userID, categoryID uint) error

	CreateTransaction(userID, categoryID uint, title string, amount float64, txType, dateStr string) (*model.Transaction, error)
	GetTransactions(userID uint, txType string) ([]model.Transaction, error)
	GetTransactionByID(userID, txID uint) (*model.Transaction, error)
	UpdateTransaction(userID, txID, categoryID uint, title string, amount float64, txType, dateStr string) (*model.Transaction, error)
	DeleteTransaction(userID, txID uint) error

	GetSummary(userID uint) (*model.TransactionSummary, error)
}

type transactionService struct {
	repo repository.TransactionRepository
}

func NewTransactionService(repo repository.TransactionRepository) TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) CreateCategory(userID uint, name string) (*model.Category, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return nil, errors.New("nama kategori tidak boleh kosong")
	}

	category := &model.Category{
		UserID: userID,
		Name: cleanName,
	}

	if err := s.repo.CreateCategory(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *transactionService) GetCategories(userID uint) ([]model.Category, error) {
	return s.repo.GetCategoriesByUser(userID)
}

func (s *transactionService) DeleteCategory(userID, categoryID uint) error {
	err := s.repo.DeleteCategory(categoryID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound){
		return errors.New("kategori tidak ditemukan")
	}
	return err
}

func (s *transactionService) CreateTransaction(userID, categoryID uint, title string, amount float64, txType, dateStr string) (*model.Transaction, error){
	if amount <= 0 {
		return nil, errors.New("Nominal transaksi harus lebih dari 0")
	}

	cleanType := strings.ToLower(strings.TrimSpace(txType))
	if cleanType != "income" && cleanType != "expense" {
		return nil, errors.New("Type harus bernilai 'income' atau 'expense'")
	}

	category, err := s.repo.FindCategoryByID(categoryID, userID)
	if err != nil {
		return nil, errors.New("Kategori tidak ditemukan atau bukan milik anda")
	}

	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	tx := &model.Transaction{
		UserID: userID,
		CategoryID: categoryID,
		Title: strings.TrimSpace(title),
		Amount: amount,
		Type: cleanType,
		TransactionDate: parsedDate,
	}

	if err := s.repo.CreateTransaction(tx); err != nil {
		return nil, err
	}

	tx.Category = category
	return tx, nil
}

func (s *transactionService) GetTransactions(userID uint, txType string) ([]model.Transaction, error){
	cleanType := strings.ToLower(strings.TrimSpace(txType))
	if cleanType != "" && cleanType != "income" && cleanType != "expense" {
		return nil, errors.New("filter type harus bernilai 'income' atau 'expense'")
	}
	return s.repo.GetTransactionByUser(userID, cleanType)
}

func (s *transactionService) GetTransactionByID(userID, txID uint) (*model.Transaction, error) {
	tx, err := s.repo.FindTransactionByID(txID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil, errors.New("transaksi tidak ditemukan")
		}
		return nil, err
	}
	return tx, nil
}

func (s *transactionService) UpdateTransaction(userID, txID, categoryID uint, title string, amount float64, txType, dateStr string) (*model.Transaction, error) {
	existingTx, err := s.repo.FindTransactionByID(txID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil, errors.New("transaksi tidak ditemukan")
		}
		return nil, err
	}

	if amount <= 0 {
		return nil, errors.New("nominal transaksi harus lebih dari 0")
	}

	cleanType := strings.ToLower(strings.TrimSpace(txType))
	if cleanType != "income" && cleanType != "expense" {
		return nil, errors.New("type harus bernilai 'income' atau 'expense'")
	}

	category, err := s.repo.FindCategoryByID(categoryID, userID)
	if err != nil {
		return nil, errors.New("kategori tidak ditemukan atau bukan milik anda")
	}

	parseDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	existingTx.CategoryID = categoryID
	existingTx.Category = category
	existingTx.Title = strings.TrimSpace(title)
	existingTx.Amount = amount
	existingTx.Type = cleanType
	existingTx.TransactionDate = parseDate

	if err := s.repo.UpdateTransaction(existingTx); err != nil {
		return nil, err
	}

	return existingTx, nil
}

func (s *transactionService) DeleteTransaction(userID, txID uint) error {
	err := s.repo.DeleteTransaction(txID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound){
		return errors.New("transaksi tidak ditemukan")
	}
	return err
}

func (s *transactionService) GetSummary(userID uint) (*model.TransactionSummary, error) {
	return s.repo.GetSummaryByUser(userID)
}