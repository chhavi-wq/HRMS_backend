
package attendance

import (
    "io"
    "net/http"
    "errors"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type AttendanceHandler struct {
    svc AttendanceService
}

func NewAttendanceHandler(svc AttendanceService) *AttendanceHandler {
    return &AttendanceHandler{
        svc: svc,
    }
}

func (h *AttendanceHandler) ClockIn(c *gin.Context) {
    var req struct{}

    if err := c.ShouldBindJSON(&req); err != nil && err != io.EOF {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid request body",
        })
        return
    }

    claimsValue, exists := c.Get("claims")

    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Unauthorized",
        })
        return
    }

    claims, ok := claimsValue.(*Claims)

    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid claims",
        })
        return
    }

    err := h.svc.ClockIn(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to clock in",
        })
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "success": true,
        "message": "Clock-in successful",
    })
}

func (h *AttendanceHandler) ClockOut(c *gin.Context) {
    claimsValue, exists := c.Get("claims")

    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Unauthorized",
        })
        return
    }

    claims, ok := claimsValue.(*Claims)

    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid claims",
        })
        return
    }

    err := h.svc.ClockOut(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        if errors.Is(err, ErrAlreadyClockedOut) {
            c.JSON(http.StatusConflict, gin.H{
                "message": "Already clocked out",
            })
            return
        }

        if errors.Is(err, gorm.ErrRecordNotFound) {
            c.JSON(http.StatusNotFound, gin.H{
                "message": "No attendance record found for today",
            })
            return
        }

        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to clock out",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Clock-out successful",
    })
}

func (h *AttendanceHandler) GetToday(c *gin.Context) {
    claimsValue, exists := c.Get("claims")

    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Unauthorized",
        })
        return
    }

    claims, ok := claimsValue.(*Claims)

    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid claims",
        })
        return
    }

    attendance, err := h.svc.GetToday(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to fetch today's attendance",
        })
        return
    }

    c.JSON(http.StatusOK, attendance)
}

func (h *AttendanceHandler) GetRegularizationBalance(c *gin.Context) {
    claimsValue, exists := c.Get("claims")

    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Unauthorized",
        })
        return
    }

    claims, ok := claimsValue.(*Claims)

    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid claims",
        })
        return
    }

    balance, err := h.svc.GetRegularizationBalance(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to fetch regularization balance",
        })
        return
    }

    c.JSON(http.StatusOK, balance)
}
