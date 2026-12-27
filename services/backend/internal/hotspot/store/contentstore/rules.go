package contentstore

import (
	"database/sql"
)

// ContentRule e uma regra de um plano. Kind domain/category resolvidos
// pelo dns-provider; ip (IP/CIDR) pela zona WAN do firewall.
type ContentRule struct {
	ID     string `json:"id"`
	PlanID string `json:"planId"`
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	Action string `json:"action"`
}

func ListContentRules(db *sql.DB, planID string) ([]ContentRule, error) {
	rows, err := db.Query(`SELECT id, plan_id, kind, value, action FROM hotspot_content_rules WHERE plan_id = $1 ORDER BY kind, value`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ContentRule{}
	for rows.Next() {
		var r ContentRule
		if err := rows.Scan(&r.ID, &r.PlanID, &r.Kind, &r.Value, &r.Action); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func InsertContentRule(db *sql.DB, planID, kind, value, action string) (ContentRule, error) {
	var r ContentRule
	err := db.QueryRow(`
		INSERT INTO hotspot_content_rules (plan_id, kind, value, action)
		VALUES ($1, $2, $3, $4)
		RETURNING id, plan_id, kind, value, action
	`, planID, kind, value, action).Scan(&r.ID, &r.PlanID, &r.Kind, &r.Value, &r.Action)
	return r, err
}

func DeleteContentRule(db *sql.DB, id string) (bool, error) {
	res, err := db.Exec(`DELETE FROM hotspot_content_rules WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
