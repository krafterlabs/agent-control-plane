package store

import (
	"acp/internal/constants"
	"fmt"
	"time"
)

func (t *Tx) PutQuota(provider, pool string, percent int, recorded, expires time.Time) error {
	if percent < 0 || percent > 100 {
		return fmt.Errorf("store: quota percent %d outside 0..100", percent)
	}
	_, err := t.q.ExecContext(t.ctx, `INSERT INTO quota(provider,pool,percent,recorded_at,expires_at) VALUES(?,?,?,?,?)
		ON CONFLICT(provider,pool) DO UPDATE SET percent=excluded.percent, recorded_at=excluded.recorded_at, expires_at=excluded.expires_at`,
		provider, pool, percent, recorded.UnixMilli(), expires.UnixMilli())
	return err
}

func (t *Tx) Quotas(now time.Time) ([]QuotaRow, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT provider,pool,percent,recorded_at,expires_at FROM quota WHERE expires_at > ? AND pool IN (?,?,?) ORDER BY provider,pool`, now.UnixMilli(), constants.QUOTA_POOL_FIVE_HOUR, constants.QUOTA_POOL_SEVEN_DAY, constants.QUOTA_POOL_SEVEN_DAY_SONNET)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuotaRow
	for rows.Next() {
		var r QuotaRow
		var a, b int64
		if err := rows.Scan(&r.Provider, &r.Pool, &r.Percent, &a, &b); err != nil {
			return nil, err
		}
		r.RecordedAt, r.ExpiresAt = time.UnixMilli(a), time.UnixMilli(b)
		out = append(out, r)
	}
	return out, rows.Err()
}

func PoolQuota(rows []QuotaRow, pool string) map[string]int {
	m := map[string]int{}
	for _, r := range rows {
		if r.Pool == pool {
			m[r.Provider] = r.Percent
		}
	}
	return m
}

func MaxQuota(rows []QuotaRow) map[string]int {
	m := map[string]int{}
	for _, r := range rows {
		if r.Pool == constants.QUOTA_POOL_SEVEN_DAY_SONNET {
			continue
		}
		if v, ok := m[r.Provider]; !ok || r.Percent > v {
			m[r.Provider] = r.Percent
		}
	}
	return m
}
