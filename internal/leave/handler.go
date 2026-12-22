
package leave

import (
    "strconv"

    "github.com/gin-gonic/gin"
    "go_backend/internal/attendance"
)

type LeaveHandler struct {
    service LeaveService
}

func NewLeaveHandler(service LeaveService) *LeaveHandler {
    return &LeaveHandler{
        service: service,
    }
}

func (h *LeaveHandler) GetAllTypes(c *gin.Context) {
    leaveTypes, err := h.service.GetAllTypes(c.Request.Context())

    if err != nil {
        c.JSON(500, gin.H{"message": "Failed to fetch leave types"})
        return
    }

    c.JSON(200, gin.H{
        "message": "Leave types fetched successfully",
        "data":    leaveTypes,
    })
}

func (h *LeaveHandler) GetBalance(c *gin.Context) {
    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(401, gin.H{"message": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(401, gin.H{"message": "Invalid claims"})
        return
    }

    balances, err := h.service.GetBalance(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        c.JSON(500, gin.H{"message": "Failed to fetch leave balance"})
        return
    }

    c.JSON(200, gin.H{
        "message": "Leave balance fetched successfully",
        "data":    balances,
    })
}

func (h *LeaveHandler) GetLeaveHistory(c *gin.Context) {
    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(401, gin.H{"message": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(401, gin.H{"message": "Invalid claims"})
        return
    }

    page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
    if err != nil || page < 1 {
        c.JSON(400, gin.H{"message": "Invalid page"})
        return
    }

    limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
    if err != nil || limit < 1 {
        c.JSON(400, gin.H{"message": "Invalid limit"})
        return
    }

    leaveType := c.Query("type")
    status := c.Query("status")

    requests, total, err := h.service.GetLeaveHistory(
        c.Request.Context(),
        claims.EmployeeID,
        page,
        limit,
        leaveType,
        status,
    )

    if err != nil {
        c.JSON(500, gin.H{"message": "Failed to fetch leave history"})
        return
    }

    c.JSON(200, gin.H{
        "message": "Leave history fetched successfully",
        "data":    requests,
        "meta": gin.H{
            "page":  page,
            "total": total,
            "limit": limit,
        },
    })
}

func (h *LeaveHandler) GetPendingLeaves(c *gin.Context) {
    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(401, gin.H{"message": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(401, gin.H{"message": "Invalid claims"})
        return
    }

    requests, err := h.service.GetPendingLeaves(
        c.Request.Context(),
        claims.EmployeeID,
    )

    if err != nil {
        c.JSON(500, gin.H{"message": "Failed to fetch pending leaves"})
        return
    }

    c.JSON(200, gin.H{
        "message": "Pending leaves fetched successfully",
        "data":    requests,
    })
}
