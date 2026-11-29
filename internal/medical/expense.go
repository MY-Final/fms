package medical

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ExpenseCreateDTO struct {
	MemberID     *api.ID          `json:"memberId"`
	VisitID      *api.ID          `json:"visitId"`
	FeeType      string           `json:"feeType"`
	ItemName     string           `json:"itemName"`
	Amount       *decimal.Decimal `json:"amount"`
	PayChannel   string           `json:"payChannel"`
	PaidDate     *api.Date        `json:"paidDate"`
	Reimbursable *bool            `json:"reimbursable"`
	Remark       string           `json:"remark"`
}

type ExpenseUpdateDTO = ExpenseCreateDTO

type ExpenseVO struct {
	ID           api.ID      `json:"id"`
	MemberID     api.ID      `json:"memberId"`
	MemberName   string      `json:"memberName"`
	VisitID      *api.ID     `json:"visitId"`
	FeeType      string      `json:"feeType"`
	ItemName     string      `json:"itemName"`
	Amount       api.Decimal `json:"amount"`
	PayChannel   *string     `json:"payChannel"`
	PaidDate     api.Date    `json:"paidDate"`
	Reimbursable bool        `json:"reimbursable"`
	Remark       *string     `json:"remark"`
	CreateTime   api.Time    `json:"createTime"`
}

type ExpenseService struct {
	db *gorm.DB
}

func NewExpenseService(db *gorm.DB) *ExpenseService { return &ExpenseService{db: db} }

func (s *ExpenseService) List(ctx context.Context, visitID *int64, memberID *int64) ([]ExpenseVO, error) {
	q := s.db.WithContext(ctx).Model(&model.MedicalExpense{})
	if visitID != nil && *visitID > 0 {
		q = q.Where("visit_id = ?", *visitID)
	}
	if memberID != nil && *memberID > 0 {
		q = q.Where("member_id = ?", *memberID)
	}
	var rows []model.MedicalExpense
	if err := q.Order("paid_date DESC").Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []ExpenseVO{}, nil
	}
	memberIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		memberIDs = append(memberIDs, r.MemberID)
	}
	var members []model.MedicalMember
	if err := s.db.WithContext(ctx).Where("id IN ?", memberIDs).Find(&members).Error; err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(members))
	for _, m := range members {
		names[m.ID] = m.Name
	}
	out := make([]ExpenseVO, 0, len(rows))
	for _, r := range rows {
		out = append(out, ExpenseVO{
			ID:           api.ID(r.ID),
			MemberID:     api.ID(r.MemberID),
			MemberName:   names[r.MemberID],
			VisitID:      idPtr(r.VisitID),
			FeeType:      r.FeeType,
			ItemName:     r.ItemName,
			Amount:       api.Dec(r.Amount),
			PayChannel:   r.PayChannel,
			PaidDate:     api.Date{Time: r.PaidDate},
			Reimbursable: r.Reimbursable == 1,
			Remark:       r.Remark,
			CreateTime:   api.Time{Time: r.CreateTime},
		})
	}
	return out, nil
}

func (s *ExpenseService) Create(ctx context.Context, dto ExpenseCreateDTO) (int64, error) {
	feeType, ok := normalizeFeeType(dto.FeeType)
	if !ok {
		return 0, appErrors.New(appErrors.MedicalFeeTypeInvalid)
	}
	amount := zeroIfNil(dto.Amount)
	if amount.IsNegative() {
		return 0, appErrors.New(appErrors.MedicalAmountInvalid)
	}
	memberID := int64(0)
	if dto.MemberID != nil {
		memberID = int64(*dto.MemberID)
	}
	if memberID <= 0 {
		return 0, appErrors.New(appErrors.MedicalMemberNotFound)
	}
	reimbursable := int8(1)
	if dto.Reimbursable != nil && !*dto.Reimbursable {
		reimbursable = 0
	}
	row := model.MedicalExpense{
		MemberID:     memberID,
		VisitID:      rawIDPtr(dto.VisitID),
		FeeType:      feeType,
		ItemName:     strings.TrimSpace(dto.ItemName),
		Amount:       amount,
		PayChannel:   trimToNull(dto.PayChannel),
		PaidDate:     dto.PaidDate.Time,
		Reimbursable: reimbursable,
		Remark:       trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *ExpenseService) Delete(ctx context.Context, id int64) error {
	var rows []model.MedicalExpense
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.MedicalExpenseNotFound)
	}
	return s.db.WithContext(ctx).Model(&model.MedicalExpense{}).Where("id = ?", id).Update("deleted", 1).Error
}

func normalizeFeeType(v string) (string, bool) {
	s := strings.ToUpper(strings.TrimSpace(v))
	if s == "" {
		return "OTHER", true
	}
	switch s {
	case "REGISTRATION", "EXAM", "MEDICINE", "TREATMENT", "HOSPITALIZATION", "CHECKUP", "OTHER":
		return s, true
	default:
		return "", false
	}
}
