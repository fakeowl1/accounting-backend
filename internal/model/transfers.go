package model

type Transfer struct {
	TransactionID uint    `gorm:"primaryKey;autoIncrement:false" json:"transactionID"`
	AccountID     uint    `gorm:"primaryKey;autoIncrement:false" json:"accountID"`
	Amount        float32 `gorm:"type:decimal(11,2)" json:"amount"`
}
