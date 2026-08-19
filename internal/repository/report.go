package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/club-expense/reimbursement/internal/model"
)

// MonthlyClubReport returns spend/headline statistics for a club within a given
// month ("YYYY-MM").
func (db *DB) MonthlyClubReport(clubID int64, month string) (*model.MonthlyClubReport, error) {
	r := &model.MonthlyClubReport{ClubID: clubID, Month: month}
	// club budget/name
	var remaining int64
	if err := db.QueryRow(`SELECT name, total_budget, remaining_budget FROM clubs WHERE id = ?`, clubID).
		Scan(&r.ClubName, &r.TotalBudget, &remaining); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query club for monthly report: %w", err)
	}
	r.RemainingBudget = remaining
	// Total spent = approved + paid + archived amounts within month.
	if err := db.QueryRow(`SELECT COALESCE(SUM(total_amount),0), COUNT(1)
		FROM reimbursements WHERE club_id = ? AND activity_date >= ? AND activity_date < ?
		AND status IN ('approved','paid','archived')`,
		clubID, month+"-01", nextMonth(month)+"-01").Scan(&r.SpentAmount, &r.ReimbCount); err != nil {
		return nil, fmt.Errorf("query monthly spend totals: %w", err)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM reimbursements WHERE club_id = ? AND activity_date >= ? AND activity_date < ?
		AND status = 'approved'`, clubID, month+"-01", nextMonth(month)+"-01").Scan(&r.ApprovedCnt); err != nil {
		return nil, fmt.Errorf("query monthly approved count: %w", err)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM reimbursements WHERE club_id = ? AND activity_date >= ? AND activity_date < ?
		AND status = 'archived'`, clubID, month+"-01", nextMonth(month)+"-01").Scan(&r.ArchivedCnt); err != nil {
		return nil, fmt.Errorf("query monthly archived count: %w", err)
	}
	return r, nil
}

// CategorySpend returns per-category spend totals within a month.
func (db *DB) CategorySpend(clubID int64, month string) ([]model.CategoryStat, error) {
	rows, err := db.Query(`SELECT ei.category, COALESCE(SUM(ei.amount),0), COUNT(1)
		FROM expense_items ei
		JOIN reimbursements r ON r.id = ei.reimbursement_id
		WHERE r.club_id = ? AND r.activity_date >= ? AND r.activity_date < ?
		AND r.status IN ('approved','paid','archived')
		GROUP BY ei.category ORDER BY SUM(ei.amount) DESC`,
		clubID, month+"-01", nextMonth(month)+"-01")
	if err != nil {
		return nil, fmt.Errorf("query monthly category spend: %w", err)
	}
	defer rows.Close()
	list := make([]model.CategoryStat, 0)
	for rows.Next() {
		var c model.CategoryStat
		if err := rows.Scan(&c.Category, &c.Amount, &c.Count); err != nil {
			return nil, fmt.Errorf("scan monthly category spend: %w", err)
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monthly category spend: %w", err)
	}
	return list, nil
}

// nextMonth computes the following "YYYY-MM" of a "YYYY-MM" string.
func nextMonth(month string) string {
	if len(month) != 7 {
		return month
	}
	y := int(month[0]-'0')*1000 + int(month[1]-'0')*100 + int(month[2]-'0')*10 + int(month[3]-'0')
	m := int(month[5]-'0')*10 + int(month[6]-'0')
	if m == 12 {
		return formatYM(y+1, 1)
	}
	return formatYM(y, m+1)
}

func formatYM(y, m int) string {
	b := []byte("0000-00")
	b[0] = byte('0' + y/1000)
	b[1] = byte('0' + (y/100)%10)
	b[2] = byte('0' + (y/10)%10)
	b[3] = byte('0' + y%10)
	b[5] = byte('0' + m/10)
	b[6] = byte('0' + m%10)
	return string(b)
}
