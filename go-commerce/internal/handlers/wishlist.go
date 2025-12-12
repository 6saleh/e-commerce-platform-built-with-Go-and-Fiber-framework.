package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"go-commerce/internal/models"
)

type WishlistHandler struct {
	store *session.Store
}

func NewWishlistHandler(store *session.Store) *WishlistHandler {
	return &WishlistHandler{
		store: store,
	}
}

// AddToWishlist adds a product to user's wishlist
func (wh *WishlistHandler) AddToWishlist(c *fiber.Ctx) error {
	sess, err := wh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	productID, err := strconv.Atoi(c.Params("productId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	// Get database connection from context
	db := c.Locals("db").(models.Database)

	err = models.AddToWishlist(models.GetSQLDB(db), userID, productID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Product added to wishlist",
	})
}

// RemoveFromWishlist removes a product from user's wishlist
func (wh *WishlistHandler) RemoveFromWishlist(c *fiber.Ctx) error {
	sess, err := wh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	productID, err := strconv.Atoi(c.Params("productId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	// Get database connection from context
	db := c.Locals("db").(models.Database)

	err = models.RemoveFromWishlist(models.GetSQLDB(db), userID, productID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Product removed from wishlist",
	})
}

// GetWishlist retrieves user's wishlist
func (wh *WishlistHandler) GetWishlist(c *fiber.Ctx) error {
	sess, err := wh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	// Get database connection from context
	db := c.Locals("db").(models.Database)

	wishlist, err := models.GetUserWishlist(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(wishlist)
}

// GetWishlistCount returns the number of items in user's wishlist
func (wh *WishlistHandler) GetWishlistCount(c *fiber.Ctx) error {
	sess, err := wh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	// Get database connection from context
	db := c.Locals("db").(models.Database)

	count, err := models.GetWishlistCount(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"count": count,
	})
}

// IsInWishlist checks if a product is in user's wishlist
func (wh *WishlistHandler) IsInWishlist(c *fiber.Ctx) error {
	sess, err := wh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	productID, err := strconv.Atoi(c.Params("productId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	// Get database connection from context
	db := c.Locals("db").(models.Database)

	inWishlist, err := models.IsInWishlist(models.GetSQLDB(db), userID, productID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"inWishlist": inWishlist,
	})
}