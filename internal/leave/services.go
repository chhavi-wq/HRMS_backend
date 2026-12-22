
package leave

import (
    "context"

    "github.com/google/uuid"
)

type LeaveService interface {
    GetAllTypes(ctx context.Context) ([]LeaveType, error)

    GetBalance(
        ctx context.Context,
        employeeID uuid.UUID,
    ) ([]balanceDTO, error)

    GetLeaveHistory(
        ctx context.Context,
        employeeID uuid.UUID,
        page int,
        limit int,
        leaveType string,
        status string,
    ) ([]LeaveRequestDTO, int, error)

    GetPendingLeaves(
        ctx context.Context,
        employeeID uuid.UUID,
    ) ([]LeaveRequestDTO, error)
}

type leaveService struct {
    repo LeaveRepo
}

func NewLeaveService(repo LeaveRepo) LeaveService {
    return &leaveService{
        repo: repo,
    }
}

func (s *leaveService) GetAllTypes(
    ctx context.Context,
) ([]LeaveType, error) {
    return s.repo.GetAllTypes(ctx)
}

func (s *leaveService) GetBalance(
    ctx context.Context,
    employeeID uuid.UUID,
) ([]balanceDTO, error) {
    return s.repo.GetBalance(ctx, employeeID)
}

func (s *leaveService) GetLeaveHistory(
    ctx context.Context,
    employeeID uuid.UUID,
    page int,
    limit int,
    leaveType string,
    status string,
) ([]LeaveRequestDTO, int, error) {
    return s.repo.GetLeaveHistory(
        ctx,
        employeeID,
        page,
        limit,
        leaveType,
        status,
    )
}

func (s *leaveService) GetPendingLeaves(
    ctx context.Context,
    employeeID uuid.UUID,
) ([]LeaveRequestDTO, error) {
    return s.repo.GetPendingLeaves(ctx, employeeID)
}
