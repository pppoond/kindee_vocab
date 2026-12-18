package repository

import (
	"kindee-vocab-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TicketRepository interface {
	// Raw SQL GET
	GetAll() ([]model.Ticket, error)
	GetByID(id uuid.UUID) (*model.Ticket, error)

	// GORM ORM Create / Update / Delete
	Create(ticket *model.Ticket) error
	UpdateStatus(id uuid.UUID, status string) error
	Delete(id uuid.UUID) error
}

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db: db}
}

// GetAll uses Raw SQL
func (r *ticketRepository) GetAll() ([]model.Ticket, error) {
	sql := `
		SELECT id, user_id, type, title, description, image_url, status, created_at
		FROM tickets
		ORDER BY created_at DESC
	`
	var tickets []model.Ticket
	if err := r.db.Raw(sql).Scan(&tickets).Error; err != nil {
		return nil, err
	}
	if tickets == nil {
		tickets = []model.Ticket{}
	}
	return tickets, nil
}

// GetByID uses Raw SQL
func (r *ticketRepository) GetByID(id uuid.UUID) (*model.Ticket, error) {
	var ticket model.Ticket
	sql := `
		SELECT id, user_id, type, title, description, image_url, status, created_at
		FROM tickets
		WHERE id = ?
		LIMIT 1
	`
	tx := r.db.Raw(sql, id).Scan(&ticket)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &ticket, nil
}

// Create uses GORM ORM
func (r *ticketRepository) Create(ticket *model.Ticket) error {
	return r.db.Create(ticket).Error
}

// UpdateStatus uses GORM ORM
func (r *ticketRepository) UpdateStatus(id uuid.UUID, status string) error {
	tx := r.db.Model(&model.Ticket{}).Where("id = ?", id).Update("status", status)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete uses GORM ORM
func (r *ticketRepository) Delete(id uuid.UUID) error {
	tx := r.db.Where("id = ?", id).Delete(&model.Ticket{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
