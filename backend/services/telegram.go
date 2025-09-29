package services

import (
	"bytes"
	"mobile-subscription-api/config"
	"mobile-subscription-api/models"
	"mobile-subscription-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type TelegramMessage struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

func SendTelegramMessage(message string) error {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	if botToken == "" || chatID == "" {
		log.Println("Telegram bot token or chat ID not configured")
		return fmt.Errorf("telegram credentials not configured")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	payload := TelegramMessage{
		ChatID: chatID,
		Text:   message,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send telegram message: %d", resp.StatusCode)
	}

	return nil
}

func CheckAndNotifyExpiring() {
	collection := config.GetCollection("subscriptions")

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		log.Println("Error fetching subscriptions:", err)
		return
	}
	defer cursor.Close(context.Background())

	var expiringSubscriptions []models.Subscription

	for cursor.Next(context.Background()) {
		var subscription models.Subscription
		if err := cursor.Decode(&subscription); err != nil {
			log.Println("Error decoding subscription:", err)
			continue
		}

		if utils.IsExpiringSoon(subscription.ExpiryDate, 5) {
			expiringSubscriptions = append(expiringSubscriptions, subscription)
		}
	}

	if len(expiringSubscriptions) > 0 {
		message := "🚨 เตือน: โปรโมชั่นที่ใกล้หมดอายุภายใน 5 วัน\n\n"

		for _, sub := range expiringSubscriptions {
			daysLeft := int(sub.ExpiryDate.Sub(time.Now()).Hours() / 24)
			message += fmt.Sprintf("📱 %s (%s)\n", sub.PhoneNumber, sub.Category)
			message += fmt.Sprintf("📋 โปรโมชั่น: %s\n", sub.Promotion)
			message += fmt.Sprintf("📅 หมดอายุ: %s (เหลือ %d วัน)\n",
				sub.ExpiryDate.Format("2006-01-02"), daysLeft)
			message += fmt.Sprintf("💰 ราคา: %.2f บาท\n\n", sub.Price)
		}

		if err := SendTelegramMessage(message); err != nil {
			log.Println("Error sending telegram notification:", err)
		} else {
			log.Printf("Sent notification for %d expiring subscriptions", len(expiringSubscriptions))
		}
	}
}

func StartNotificationScheduler() {
	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		for {
			select {
			case <-ticker.C:
				CheckAndNotifyExpiring()
			}
		}
	}()

	CheckAndNotifyExpiring()
	log.Println("Notification scheduler started")
}