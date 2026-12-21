
package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AddressHandler struct {
	DB *pgxpool.Pool
}

type AddressRequest struct {
	Label       string `json:"label" binding:"required,max=100"`
	AddressLine string `json:"address_line" binding:"required"`
	City        string `json:"city" binding:"required,max=100"`
	Country     string `json:"country" binding:"required,max=100"`
	PostalCode  string `json:"postal_code"`
}

type Address struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	Label       string `json:"label"`
	AddressLine string `json:"address_line"`
	City        string `json:"city"`
	Country     string `json:"country"`
	PostalCode  string `json:"postal_code"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Create a new address
func (h *AddressHandler) Create(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid address information.",
		})
		return
	}

	var address Address

	err := h.DB.QueryRow(
		c.Request.Context(),
		`INSERT INTO addresses
		(user_id, label, address_line, city, country, postal_code)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		RETURNING id, user_id, label, address_line, city,
		country, COALESCE(postal_code, ''), created_at::text, updated_at::text`,
		userID,
		req.Label,
		req.AddressLine,
		req.City,
		req.Country,
		req.PostalCode,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Label,
		&address.AddressLine,
		&address.City,
		&address.Country,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	if err != nil {
		log.Printf("CREATE ADDRESS ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not create address.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Address created successfully!",
		"address": address,
	})
}

// Get all addresses belonging to the logged-in user
func (h *AddressHandler) GetAll(c *gin.Context) {
	userID := c.GetInt64("userID")

	rows, err := h.DB.Query(
		c.Request.Context(),
		`SELECT id, user_id, label, address_line, city, country,
		COALESCE(postal_code, ''), created_at::text, updated_at::text
		FROM addresses
		WHERE user_id = $1
		ORDER BY id DESC`,
		userID,
	)
	if err != nil {
		log.Printf("GET ADDRESSES ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not retrieve addresses.",
		})
		return
	}
	defer rows.Close()

	addresses := []Address{}

	for rows.Next() {
		var address Address

		if err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.Label,
			&address.AddressLine,
			&address.City,
			&address.Country,
			&address.PostalCode,
			&address.CreatedAt,
			&address.UpdatedAt,
		); err != nil {
			log.Printf("SCAN ADDRESS ERROR: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not read addresses.",
			})
			return
		}

		addresses = append(addresses, address)
	}

	if err := rows.Err(); err != nil {
		log.Printf("ADDRESS ROWS ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not read addresses.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"addresses": addresses,
	})
}

// Get one address belonging to the logged-in user
func (h *AddressHandler) GetOne(c *gin.Context) {
	userID := c.GetInt64("userID")
	addressID := c.Param("id")

	var address Address

	err := h.DB.QueryRow(
		c.Request.Context(),
		`SELECT id, user_id, label, address_line, city, country,
		COALESCE(postal_code, ''), created_at::text, updated_at::text
		FROM addresses
		WHERE id = $1 AND user_id = $2`,
		addressID,
		userID,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Label,
		&address.AddressLine,
		&address.City,
		&address.Country,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Address not found.",
		})
		return
	}

	if err != nil {
		log.Printf("GET ADDRESS ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not retrieve address.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"address": address,
	})
}

// Update an address belonging to the logged-in user
func (h *AddressHandler) Update(c *gin.Context) {
	userID := c.GetInt64("userID")
	addressID := c.Param("id")

	var req AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid address information.",
		})
		return
	}

	var address Address

	err := h.DB.QueryRow(
		c.Request.Context(),
		`UPDATE addresses
		SET label = $1,
			address_line = $2,
			city = $3,
			country = $4,
			postal_code = NULLIF($5, ''),
			updated_at = NOW()
		WHERE id = $6 AND user_id = $7
		RETURNING id, user_id, label, address_line, city, country,
		COALESCE(postal_code, ''), created_at::text, updated_at::text`,
		req.Label,
		req.AddressLine,
		req.City,
		req.Country,
		req.PostalCode,
		addressID,
		userID,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Label,
		&address.AddressLine,
		&address.City,
		&address.Country,
		&address.PostalCode,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Address not found.",
		})
		return
	}

	if err != nil {
		log.Printf("UPDATE ADDRESS ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not update address.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Address updated successfully!",
		"address": address,
	})
}

// Delete an address belonging to the logged-in user
func (h *AddressHandler) Delete(c *gin.Context) {
	userID := c.GetInt64("userID")
	addressID := c.Param("id")

	result, err := h.DB.Exec(
		c.Request.Context(),
		`DELETE FROM addresses WHERE id = $1 AND user_id = $2`,
		addressID,
		userID,
	)

	if err != nil {
		log.Printf("DELETE ADDRESS ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not delete address.",
		})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Address not found.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Address deleted successfully!",
	})
}
