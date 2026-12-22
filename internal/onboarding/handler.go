
package onboarding

import (
    "net/http"
"log"
"github.com/go-playground/validator/v10"
    "github.com/gin-gonic/gin"
    "go_backend/internal/attendance"
)
var validate = validator.New()

type OnboardingHandler struct {
    service OnboardingService
    aesKey  []byte
}

func NewOnboardingHandler(
    service OnboardingService,
    aesKey []byte,
) *OnboardingHandler {
    return &OnboardingHandler{
        service: service,
        aesKey:  aesKey,
    }
}
func (h *OnboardingHandler) GetFullProfile(c *gin.Context) {

    // Get employee ID from JWT claims
    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Unauthorized",
        })
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid claims",
        })
        return
    }

    // Call service
    profile, err := h.service.GetFullProfile(
        c.Request.Context(),
        claims.EmployeeID,
    )

	
if err != nil {
    log.Println("GetFullProfile database error:", err)

    c.JSON(http.StatusInternalServerError, gin.H{
        "message": "Failed to fetch employee profile",
    })
    return
}

    c.JSON(http.StatusOK, gin.H{
        "message": "Employee profile fetched successfully",
        "data": profile,
    })
}
func (h *OnboardingHandler) UpdatePrimaryDetails(c *gin.Context) {

    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
        return
    }

    var req PrimaryDetailsRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }

    if err := validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := h.service.UpdatePrimaryDetails(
        c.Request.Context(),
        claims.EmployeeID,
        &req,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Primary details updated successfully",
    })
}

func (h *OnboardingHandler) UpdateContact(c *gin.Context) {

    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
        return
    }

    var req ContactRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }

    if err := validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := h.service.UpdateContact(
        c.Request.Context(),
        claims.EmployeeID,
        &req,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Contact details updated successfully",
    })
}

func (h *OnboardingHandler) SaveIdentity(c *gin.Context) {

    claimsValue, exists := c.Get("claims")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    claims, ok := claimsValue.(*attendance.Claims)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
        return
    }

    var req IdentityRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
        return
    }

    if err := validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := h.service.SaveIdentity(
        c.Request.Context(),
        claims.EmployeeID,
        &req,
        h.aesKey,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Identity document saved securely",
    })
}

func (h *OnboardingHandler) GetCompletion(c *gin.Context) {
    claims, exists := c.Get("claims")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

   employeeClaims, ok := claims.(*attendance.Claims)
if !ok {
    c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid claims"})
    return
}

    result, err := h.service.ComputeCompletion(
        c.Request.Context(),
        employeeClaims.EmployeeID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Onboarding completion fetched successfully",
        "data": result,
    })
}