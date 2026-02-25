package handlers

import (
	"net/http"

	"data-connectors/models"

	"strconv"

	"github.com/gin-gonic/gin"
)

// In-memory storage for students (in production, use a database)
var students []models.Student
var nextID = 1

// AddStudent handles POST /api/students
// This endpoint adds a new student to the list
func AddStudent(c *gin.Context) {
	var newStudent models.Student

	// Bind JSON request body to Student struct
	if err := c.ShouldBindJSON(&newStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Assign ID to the new student
	newStudent.ID = nextID
	nextID++

	// Add student to the list
	students = append(students, newStudent)

	// Return success response
	c.JSON(http.StatusCreated, gin.H{
		"message": "Student added successfully",
		"student": newStudent,
	})
}

// GetStudents handles GET /api/students
// This endpoint returns the list of all students
func GetStudents(c *gin.Context) {
	// Return the list of students
	c.JSON(http.StatusOK, gin.H{
		"count":    len(students),
		"students": students,
	})
}

// DeleteStudent handles DELETE /api/students/:id
// This endpoint deletes a student by ID
func DeleteStudent(c *gin.Context) {

	// Get ID from URL parameter
	idParam := c.Param("id")

	// Convert string ID to integer
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID",
		})
		return
	}

	// Find student index
	index := -1
	for i, student := range students {
		if student.ID == id {
			index = i
			break
		}
	}

	// If student not found
	if index == -1 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Student not found",
		})
		return
	}

	// Remove student from slice
	students = append(students[:index], students[index+1:]...)

	// Send success response
	c.JSON(http.StatusOK, gin.H{
		"message": "Student deleted successfully",
	})
}
