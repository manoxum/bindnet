package accounts

import (
	"context"
	"database/sql"
	"fmt"

	"bindnet/backend/internal/pangolin/api"
)

func LoadConfig(ctx context.Context, db *sql.DB, id string) (api.Config, error) {
	var c api.Config
	err := db.QueryRowContext(ctx, `SELECT id,name,api_url,endpoint,org_id,api_key FROM pangolin_accounts WHERE id=$1`, id).Scan(&c.ID, &c.Name, &c.APIURL, &c.Endpoint, &c.OrgID, &c.APIKey)
	c.Configured = c.APIKey != ""
	return c, err
}

func saveConfig(ctx context.Context, db *sql.DB, c api.Config) error {
	_, err := db.ExecContext(ctx, `UPDATE pangolin_accounts SET name=$2,api_url=$3,endpoint=$4,org_id=$5,api_key=$6,updated_at=CURRENT_TIMESTAMP WHERE id=$1`, c.ID, c.Name, c.APIURL, c.Endpoint, c.OrgID, c.APIKey)
	return err
}

func ManagedSites(ctx context.Context, db *sql.DB, account string) ([]api.Site, error) {
	rows, err := db.QueryContext(ctx, `SELECT site_id,name,newt_id,secret FROM pangolin_account_sites WHERE account_id=$1 ORDER BY site_id`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sites := []api.Site{}
	for rows.Next() {
		var site api.Site
		site.Managed = true
		site.Type = "newt"
		if err := rows.Scan(&site.SiteID, &site.Name, &site.NewtID, &site.Secret); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}
	return sites, rows.Err()
}

func InsertSite(ctx context.Context, db *sql.DB, account string, s api.Site) error {
	_, err := db.ExecContext(ctx, `INSERT INTO pangolin_account_sites(account_id,site_id,name,newt_id,secret) VALUES($1,$2,$3,$4,$5)`, account, s.SiteID, s.Name, s.NewtID, s.Secret)
	return err
}
func (s *Service) LocalSite(ctx context.Context, account string, id int) (api.Site, error) {
	sites, err := ManagedSites(ctx, s.DB, account)
	if err != nil {
		return api.Site{}, err
	}
	for _, site := range sites {
		if site.SiteID == id {
			return site, nil
		}
	}
	return api.Site{}, fmt.Errorf("este site não é gerido pelo Bindnet")
}
