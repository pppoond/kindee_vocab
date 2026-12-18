package usecase

import (
	"fmt"
	"log"
	"strings"
	"time"

	"kindee-vocab-backend/internal/model"
	"kindee-vocab-backend/internal/repository"
	"kindee-vocab-backend/pkg/supabase"
	"kindee-vocab-backend/pkg/telegram"

	"github.com/google/uuid"
)

type CreateTicketInput struct {
	Title       string
	Type        string
	Description string
	ImageData   []byte
	ImageExt    string
	ContentType string
	UserToken   string
}

type TicketUsecase interface {
	GetAll() ([]model.Ticket, error)
	Create(userID uuid.UUID, input CreateTicketInput) (*model.Ticket, error)
	Resolve(id uuid.UUID) error
	Delete(id uuid.UUID, userToken string) error
}

type ticketUsecase struct {
	repo              repository.TicketRepository
	systemSettingRepo repository.SystemSettingRepository
	storageClient     *supabase.StorageClient
}

func NewTicketUsecase(
	repo repository.TicketRepository,
	systemSettingRepo repository.SystemSettingRepository,
	storageClient *supabase.StorageClient,
) TicketUsecase {
	return &ticketUsecase{
		repo:              repo,
		systemSettingRepo: systemSettingRepo,
		storageClient:     storageClient,
	}
}

func (u *ticketUsecase) GetAll() ([]model.Ticket, error) {
	return u.repo.GetAll()
}

func (u *ticketUsecase) Create(userID uuid.UUID, input CreateTicketInput) (*model.Ticket, error) {
	title := strings.TrimSpace(input.Title)
	ticketType := strings.TrimSpace(input.Type)
	description := strings.TrimSpace(input.Description)
	if title == "" || ticketType == "" || description == "" {
		return nil, fmt.Errorf("missing required fields")
	}

	var imageURL *string
	if len(input.ImageData) > 0 {
		if len(input.ImageData) > 5*1024*1024 {
			return nil, fmt.Errorf("image size should be less than 5MB")
		}
		ext := strings.TrimLeft(input.ImageExt, ".")
		if ext == "" {
			ext = "png"
		}
		fileName := fmt.Sprintf("tickets/%s-%d.%s", userID.String(), time.Now().UnixMilli(), ext)
		uploadedURL, err := u.storageClient.Upload(fileName, input.ContentType, input.ImageData, input.UserToken)
		if err != nil {
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		imageURL = &uploadedURL
	}

	ticket := &model.Ticket{
		UserID:      userID,
		Type:        ticketType,
		Title:       title,
		Description: description,
		ImageURL:    imageURL,
		Status:      "open",
		CreatedAt:   time.Now().UTC(),
	}

	if err := u.repo.Create(ticket); err != nil {
		return nil, err
	}

	// Send Telegram notification asynchronously
	go u.notifyTelegram(ticket)

	return ticket, nil
}

func (u *ticketUsecase) notifyTelegram(ticket *model.Ticket) {
	tokenSetting, err := u.systemSettingRepo.GetByKey("telegram_notify_token")
	if err != nil || tokenSetting == nil || tokenSetting.Value == "" {
		return
	}

	chatIDSetting, _ := u.systemSettingRepo.GetByKey("telegram_chat_id")

	botToken := tokenSetting.Value
	targetChatID := ""
	if chatIDSetting != nil {
		targetChatID = chatIDSetting.Value
	}

	if strings.Contains(botToken, "|") {
		parts := strings.SplitN(botToken, "|", 2)
		botToken = parts[0]
		targetChatID = parts[1]
	} else if strings.Contains(botToken, ",") {
		parts := strings.SplitN(botToken, ",", 2)
		botToken = parts[0]
		targetChatID = parts[1]
	}

	if strings.TrimSpace(botToken) == "" || strings.TrimSpace(targetChatID) == "" {
		return
	}

	msg := fmt.Sprintf(
		"🎫 <b>New Ticket: %s</b>\n\n<b>Type:</b> %s\n<b>User ID:</b> %s\n\n<b>Description:</b>\n%s",
		ticket.Title, ticket.Type, ticket.UserID.String(), ticket.Description,
	)
	if ticket.ImageURL != nil && *ticket.ImageURL != "" {
		msg += fmt.Sprintf("\n\n<a href=\"%s\">📷 View Attached Image</a>", *ticket.ImageURL)
	}

	if err := telegram.SendMessage(botToken, targetChatID, msg); err != nil {
		log.Printf("Telegram notification error: %v", err)
	}
}

func (u *ticketUsecase) Resolve(id uuid.UUID) error {
	return u.repo.UpdateStatus(id, "resolved")
}

func (u *ticketUsecase) Delete(id uuid.UUID, userToken string) error {
	ticket, err := u.repo.GetByID(id)
	if err == nil && ticket != nil && ticket.ImageURL != nil && *ticket.ImageURL != "" {
		parts := strings.Split(*ticket.ImageURL, "/")
		fileName := parts[len(parts)-1]
		if fileName != "" {
			if delErr := u.storageClient.Delete([]string{"tickets/" + fileName}, userToken); delErr != nil {
				log.Printf("Failed to delete ticket image from storage: %v", delErr)
			}
		}
	}

	return u.repo.Delete(id)
}
