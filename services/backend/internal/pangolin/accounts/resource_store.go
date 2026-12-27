package accounts

import "context"

func (s *Service) ResourceIDs(ctx context.Context, account string) (map[int]int, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT resource_id,site_id FROM pangolin_account_resources WHERE account_id=$1`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[int]int{}
	for rows.Next() {
		var id, site int
		if err := rows.Scan(&id, &site); err != nil {
			return nil, err
		}
		ids[id] = site
	}
	return ids, rows.Err()
}

func (s *Service) ResourceDomains(ctx context.Context, account string) (map[int]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT resource_id,local_domain FROM pangolin_account_resources WHERE account_id=$1`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int]string{}
	for rows.Next() {
		var id int
		var domain string
		if err = rows.Scan(&id, &domain); err != nil {
			return nil, err
		}
		result[id] = domain
	}
	return result, rows.Err()
}
