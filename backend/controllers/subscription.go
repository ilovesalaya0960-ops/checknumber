package controllers

import (
	"mobile-subscription-api/config"
	"mobile-subscription-api/models"
	"mobile-subscription-api/utils"
	"context"
	"encoding/csv"
	"encoding/json"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateSubscription(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	var subscription models.Subscription
	if err := c.BodyParser(&subscription); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	subscription.ID = primitive.NewObjectID()
	subscription.CreatedAt = time.Now()
	subscription.ExpiryDate = utils.CalculateExpiryDate(subscription.StartDate)

	result, err := collection.InsertOne(context.Background(), subscription)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create subscription"})
	}

	subscription.ID = result.InsertedID.(primitive.ObjectID)
	return c.Status(201).JSON(subscription)
}

func GetSubscriptions(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	category := c.Query("category")
	carrier := c.Query("carrier")
	page := c.Query("page", "1")
	limit := c.Query("limit", "10")

	pageInt, _ := strconv.Atoi(page)
	limitInt, _ := strconv.Atoi(limit)
	skip := (pageInt - 1) * limitInt

	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if carrier != "" {
		filter["carrier"] = carrier
	}

	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(limitInt)).SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(context.Background(), filter, opts)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch subscriptions"})
	}
	defer cursor.Close(context.Background())

	var subscriptions []models.Subscription
	if err = cursor.All(context.Background(), &subscriptions); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to parse subscriptions"})
	}

	total, _ := collection.CountDocuments(context.Background(), filter)

	return c.JSON(fiber.Map{
		"data":  subscriptions,
		"total": total,
		"page":  pageInt,
		"limit": limitInt,
	})
}

func GetSubscription(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var subscription models.Subscription
	err = collection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&subscription)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Subscription not found"})
	}

	return c.JSON(subscription)
}

func UpdateSubscription(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var updateData bson.M
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if startDate, ok := updateData["start_date"]; ok {
		if startDateStr, ok := startDate.(string); ok {
			if parsedDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
				updateData["start_date"] = parsedDate
				updateData["expiry_date"] = utils.CalculateExpiryDate(parsedDate)
			}
		}
	}

	result, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update subscription"})
	}

	if result.MatchedCount == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Subscription not found"})
	}

	return c.JSON(fiber.Map{"message": "Subscription updated successfully"})
}

func DeleteSubscription(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	result, err := collection.DeleteOne(context.Background(), bson.M{"_id": objID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete subscription"})
	}

	if result.DeletedCount == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Subscription not found"})
	}

	return c.JSON(fiber.Map{"message": "Subscription deleted successfully"})
}

func ExportSubscriptions(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	format := c.Query("format", "json")
	category := c.Query("category")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if startDate != "" && endDate != "" {
		start, _ := time.Parse("2006-01-02", startDate)
		end, _ := time.Parse("2006-01-02", endDate)
		filter["created_at"] = bson.M{
			"$gte": start,
			"$lte": end,
		}
	}

	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch subscriptions"})
	}
	defer cursor.Close(context.Background())

	var subscriptions []models.Subscription
	if err = cursor.All(context.Background(), &subscriptions); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to parse subscriptions"})
	}

	if format == "csv" {
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", "attachment; filename=subscriptions.csv")

		var csvData strings.Builder
		writer := csv.NewWriter(&csvData)

		headers := []string{"Phone Number", "Category", "Carrier", "Promotion", "Price", "Start Date", "Expiry Date", "SIM Expiry Date"}
		writer.Write(headers)

		for _, sub := range subscriptions {
			record := []string{
				sub.PhoneNumber,
				sub.Category,
				sub.Carrier,
				sub.Promotion,
				strconv.FormatFloat(sub.Price, 'f', 2, 64),
				sub.StartDate.Format("2006-01-02"),
				sub.ExpiryDate.Format("2006-01-02"),
				sub.SimExpiryDate.Format("2006-01-02"),
			}
			writer.Write(record)
		}
		writer.Flush()

		return c.SendString(csvData.String())
	}

	c.Set("Content-Type", "application/json")
	c.Set("Content-Disposition", "attachment; filename=subscriptions.json")
	jsonData, _ := json.MarshalIndent(subscriptions, "", "  ")
	return c.Send(jsonData)
}

func GetCategories(c *fiber.Ctx) error {
	return c.JSON(models.Categories)
}

func GetCarriers(c *fiber.Ctx) error {
	return c.JSON(models.Carriers)
}

func GetExpiringSoon(c *fiber.Ctx) error {
	collection := config.GetCollection("subscriptions")

	days := c.Query("days", "5")
	daysInt, _ := strconv.Atoi(days)

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch subscriptions"})
	}
	defer cursor.Close(context.Background())

	var expiring []models.Subscription
	for cursor.Next(context.Background()) {
		var subscription models.Subscription
		if err := cursor.Decode(&subscription); err != nil {
			log.Println("Error decoding subscription:", err)
			continue
		}

		if utils.IsExpiringSoon(subscription.ExpiryDate, daysInt) {
			expiring = append(expiring, subscription)
		}
	}

	return c.JSON(expiring)
}