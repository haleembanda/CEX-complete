package db

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string    `gorm:"uniqueIndex;not null"`
	PasswordHash string    `gorm:"not null"`
	KYCStatus    string    `gorm:"default:'pending'"` // none, pending, verified, rejected
	TwoFASecret  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Wallet struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID        uuid.UUID `gorm:"index"`
	Currency      string    `gorm:"size:10;index"` // BTC, USD, ETH
	Balance       float64   `gorm:"default:0"`
	LockedBalance float64   `gorm:"default:0"` // Amount locked in open orders
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type OrderSQL struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"index"`
	Pair      string    `gorm:"index"` // e.g. BTC-USD
	Side      string    // buy, sell
	Type      string    // limit, market
	Price     float64
	Amount    float64
	Filled    float64 `gorm:"default:0"`
	Status    string  `gorm:"index"` // open, partial, filled, cancelled
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Transaction struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	WalletID  uuid.UUID `gorm:"index"`
	Type      string    // deposit, withdrawal, trade_debit, trade_credit
	Amount    float64
	TxHash    string    // For crypto deposits/withdrawals
	CreatedAt time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{}, &Wallet{}, &OrderSQL{}, &Transaction{})
}
