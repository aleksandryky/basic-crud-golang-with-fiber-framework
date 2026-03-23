package handlers

import (
	"strconv"

	"basic-crud-golang-with-fiber-framework/database"
	"basic-crud-golang-with-fiber-framework/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type TaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

func CreateTask(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}

	var req TaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request body"})
	}
	if req.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "title is required"})
	}

	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		Done:        req.Done,
		UserID:      userID,
	}

	if err := database.DB.Create(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to create task"})
	}

	return c.Status(fiber.StatusCreated).JSON(task)
}

func ListTasks(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}

	var tasks []models.Task
	if err := database.DB.Where("user_id = ?", userID).Order("id desc").Find(&tasks).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to fetch tasks"})
	}

	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid task id"})
	}

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}

	return c.JSON(task)
}

func UpdateTask(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid task id"})
	}

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}

	var req TaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid request body"})
	}

	task.Title = req.Title
	task.Description = req.Description
	task.Done = req.Done

	if err := database.DB.Save(&task).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to update task"})
	}

	return c.JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "unauthorized"})
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid task id"})
	}

	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Task{})
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "failed to delete task"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "task not found"})
	}

	return c.JSON(fiber.Map{"message": "task deleted"})
}

// HTML helpers

func TasksPage(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Redirect("/login")
	}

	var tasks []models.Task
	_ = database.DB.Where("user_id = ?", userID).Order("id desc").Find(&tasks).Error

	return c.Render("tasks", fiber.Map{
		"Title": "Tasks",
		"Tasks": tasks,
		"Form":  fiber.Map{},
	}, "layout")
}

func TasksCreateFromForm(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Redirect("/login")
	}

	form := fiber.Map{
		"Title":       c.FormValue("title"),
		"Description": c.FormValue("description"),
		"Done":        c.FormValue("done") == "on",
	}

	if form["Title"] == "" {
		return renderTasksWithMessage(c, userID, "Title is required", "", form)
	}

	task := models.Task{
		Title:       form["Title"].(string),
		Description: form["Description"].(string),
		Done:        form["Done"].(bool),
		UserID:      userID,
	}
	_ = database.DB.Create(&task).Error

	return renderTasksWithMessage(c, userID, "", "Task created", fiber.Map{})
}

func TasksToggleDone(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Redirect("/login")
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return renderTasksWithMessage(c, userID, "Invalid task ID", "", nil)
	}

	var task models.Task
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
		return renderTasksWithMessage(c, userID, "Task not found", "", nil)
	}

	task.Done = !task.Done
	_ = database.DB.Save(&task).Error

	return renderTasksWithMessage(c, userID, "", "Task updated", nil)
}

func TasksDeleteFromForm(c *fiber.Ctx) error {
	userID, err := getUserIDFromToken(c)
	if err != nil {
		return c.Redirect("/login")
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return renderTasksWithMessage(c, userID, "Invalid task ID", "", nil)
	}

	_ = database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Task{})

	return renderTasksWithMessage(c, userID, "", "Task deleted", nil)
}

func renderTasksWithMessage(c *fiber.Ctx, userID uint, errorMsg string, successMsg string, form fiber.Map) error {
	var tasks []models.Task
	_ = database.DB.Where("user_id = ?", userID).Order("id desc").Find(&tasks).Error

	if form == nil {
		form = fiber.Map{}
	}

	return c.Render("tasks", fiber.Map{
		"Title":   "Tasks",
		"Tasks":   tasks,
		"Form":    form,
		"Error":   errorMsg,
		"Success": successMsg,
	}, "layout")
}

func getUserIDFromToken(c *fiber.Ctx) (uint, error) {
	user, ok := c.Locals("user").(*jwt.Token)
	if !ok {
		return 0, fiber.ErrUnauthorized
	}

	claims, ok := user.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fiber.ErrUnauthorized
	}

	idFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, fiber.ErrUnauthorized
	}

	return uint(idFloat), nil
}
