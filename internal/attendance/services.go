
package attendance

import (
    "context"

    "github.com/google/uuid"
)

type AttendanceService interface {
    ClockIn(ctx context.Context, employeeID uuid.UUID) error

    ClockOut(ctx context.Context, employeeID uuid.UUID) error

    GetToday(ctx context.Context, employeeID uuid.UUID) (AttendanceDayDTO, error)

    GetRegularizationBalance(
        ctx context.Context,
        employeeID uuid.UUID,
    ) (BalanceDTO, error)
}

type attendanceService struct {
    repo AttendanceRepo
}

func NewAttendanceService(repo AttendanceRepo) AttendanceService {
    return &attendanceService{
        repo: repo,
    }
}

func (s *attendanceService) ClockIn(
    ctx context.Context,
    employeeID uuid.UUID,
) error {
    return s.repo.InsertClockIn(ctx, employeeID)
}

func (s *attendanceService) ClockOut(
    ctx context.Context,
    employeeID uuid.UUID,
) error {
    return s.repo.ClockOut(ctx, employeeID)
}

func (s *attendanceService) GetToday(
    ctx context.Context,
    employeeID uuid.UUID,
) (AttendanceDayDTO, error) {
    return s.repo.GetToday(ctx, employeeID)
}

func (s *attendanceService) GetRegularizationBalance(
    ctx context.Context,
    employeeID uuid.UUID,
) (BalanceDTO, error) {
    return s.repo.GetRegularizationBalance(ctx, employeeID)
}
