package cmd

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"ubersnaptest/internal/services/coupon"
)

func Execute() error {
	// Initialize database connection
	ctx := context.Background()
	dbpool, err := pgxpool.New(ctx, "postgres://user:password@postgres:5432/coupondb")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbpool.Close()

	// Initialize services
	couponRepository := coupon.NewRepository(dbpool)
	couponService := coupon.NewService(couponRepository)

	// Initialize router
	router := gin.Default()

	// Initialize handlers
	h := coupon.NewHandler(couponService)

	// Routes
	api := router.Group("/api")
	{
		coupons := api.Group("/coupons")
		{
			coupons.POST("", h.CreateCoupon)
			coupons.POST("/claim", h.ClaimCoupon)
			coupons.GET("/:name", h.GetCouponDetails)
		}
	}

	// Start server
	return router.Run(":8080")
}
