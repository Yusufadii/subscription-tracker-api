package repository

import (
	"SubscriptionTracker/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	CreateCategory(category *model.Category) error
	GetCategoriesByUser(userID uint) ([]model.Category, error)
	FindCategoryByID(CategoryID, userID uint) (*model.Category, error)
	DeleteCategory(CategoryID, userID uint) error

	CreateTransaction(tx *model.Transaction) error
	GetTransactionByUser(userID uint, txType string) ([]model.Transaction, error)
	FindTransactionByID(TxID, userID uint) (*model.Transaction, error)
	UpdateTransaction(tx *model.Transaction) error
	DeleteTransaction(txID, userID uint) error

	GetSummaryByUser(userID uint) (*model.TransactionSummary, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) CreateCategory(category *model.Category) error {
	return r.db.Create(category).Error
}

func (r *transactionRepository) GetCategoriesByUser(userID uint) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Where("user_id = ?", userID).Order("id ASC").Find(&categories).Error
	return categories, err
}

func (r *transactionRepository) FindCategoryByID(categoryID, userID uint) (*model.Category, error){
	var category model.Category
	err := r.db.Where("id = ? AND user_id = ?", categoryID, userID).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *transactionRepository) DeleteCategory(categoryID, userID uint) error {
	res := r.db.Where("id = ? AND user_id = ?", categoryID, userID).Delete(&model.Category{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *transactionRepository) CreateTransaction(tx *model.Transaction) error {
	return r.db.Create(tx).Error
}

func (r *transactionRepository) GetTransactionByUser(userID uint, txType string) ([]model.Transaction, error){
	var transactions []model.Transaction
	query := r.db.Preload("User").Preload("Category").Where("user_id = ?", userID)

	if txType != "" {
		query = query.Where("type = ?", txType)
	}

	err := query.Order("transaction_date DESC, id DESC").Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) FindTransactionByID(txID, userID uint) (*model.Transaction, error){
	var tx model.Transaction
	err := r.db.Preload("Category").Where("id = ? AND user_id = ?", txID, userID).First(&tx).Error
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) UpdateTransaction(tx *model.Transaction) error {
	return r.db.Save(tx).Error
}

func (r *transactionRepository) DeleteTransaction(txID, userID uint) error {
	res := r.db.Where("id = ? AND user_id = ?", txID, userID).Delete(&model.Transaction{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *transactionRepository) GetSummaryByUser(userID uint) (*model.TransactionSummary, error) {
	var summary model.TransactionSummary

	err := r.db.Model(&model.Transaction{}).
		Select(`
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS total_expense
		`).
		Where("user_id = ?", userID).
		Scan(&summary).Error

	if err != nil {
		return nil, err
	}

	summary.Balance = summary.TotalIncome - summary.TotalExpense
	return &summary, nil
}