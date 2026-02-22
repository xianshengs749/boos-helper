package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"boos-helper/backend-go/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobService struct {
	pool *pgxpool.Pool
}

func NewJobService(pool *pgxpool.Pool) *JobService {
	return &JobService{pool: pool}
}

func (s *JobService) IngestBatch(ctx context.Context, payload models.JobBatchPayload) (int64, error) {
	const q = `
INSERT INTO jobs (
	encrypt_job_id, security_id, lid, job_name, salary_desc, city_name, area_district,
	brand_name, brand_scale_name, brand_industry, experience_name, degree_name,
	labels, boss_name, boss_title, active_time_desc, post_description, address,
	crawled_at, source, raw_payload, updated_at
) VALUES (
	$1,$2,$3,$4,$5,$6,$7,
	$8,$9,$10,$11,$12,
	$13,$14,$15,$16,$17,$18,
	$19,$20,$21,NOW()
)
ON CONFLICT (encrypt_job_id)
DO UPDATE SET
	security_id = EXCLUDED.security_id,
	lid = EXCLUDED.lid,
	job_name = EXCLUDED.job_name,
	salary_desc = EXCLUDED.salary_desc,
	city_name = EXCLUDED.city_name,
	area_district = EXCLUDED.area_district,
	brand_name = EXCLUDED.brand_name,
	brand_scale_name = EXCLUDED.brand_scale_name,
	brand_industry = EXCLUDED.brand_industry,
	experience_name = EXCLUDED.experience_name,
	degree_name = EXCLUDED.degree_name,
	labels = EXCLUDED.labels,
	boss_name = EXCLUDED.boss_name,
	boss_title = EXCLUDED.boss_title,
	active_time_desc = EXCLUDED.active_time_desc,
	post_description = EXCLUDED.post_description,
	address = EXCLUDED.address,
	crawled_at = EXCLUDED.crawled_at,
	source = EXCLUDED.source,
	raw_payload = EXCLUDED.raw_payload,
	updated_at = NOW();`

	var n int64
	for _, item := range payload.Items {
		if item.EncryptJobID == "" {
			continue
		}
		if item.CrawledAt.IsZero() {
			item.CrawledAt = time.Now().UTC()
		}
		raw, _ := json.Marshal(item)
		_, err := s.pool.Exec(ctx, q,
			item.EncryptJobID, item.SecurityID, item.LID, item.JobName, item.SalaryDesc, item.CityName, item.AreaDistrict,
			item.BrandName, item.BrandScaleName, item.BrandIndustry, item.ExperienceName, item.DegreeName,
			item.Labels, item.BossName, item.BossTitle, item.ActiveTimeDesc, item.PostDescription, item.Address,
			item.CrawledAt, item.Source, raw,
		)
		if err != nil {
			return n, fmt.Errorf("upsert job %s: %w", item.EncryptJobID, err)
		}
		n++
	}
	return n, nil
}

func (s *JobService) QueryJobs(ctx context.Context, f models.QueryFilter) ([]models.JobItem, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	base := `
SELECT encrypt_job_id, security_id, lid, job_name, salary_desc, city_name, area_district,
       brand_name, brand_scale_name, brand_industry, experience_name, degree_name,
       labels, boss_name, boss_title, active_time_desc, post_description, address,
       crawled_at, source
FROM jobs
WHERE 1=1`

	args := make([]any, 0, 8)
	idx := 1
	if f.Q != "" {
		base += fmt.Sprintf(" AND (job_name ILIKE $%d OR post_description ILIKE $%d)", idx, idx)
		args = append(args, "%"+f.Q+"%")
		idx++
	}
	if f.City != "" {
		base += fmt.Sprintf(" AND city_name = $%d", idx)
		args = append(args, f.City)
		idx++
	}
	if f.Brand != "" {
		base += fmt.Sprintf(" AND brand_name ILIKE $%d", idx)
		args = append(args, "%"+f.Brand+"%")
		idx++
	}
	base += fmt.Sprintf(" ORDER BY updated_at DESC LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := s.pool.Query(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.JobItem, 0)
	for rows.Next() {
		var it models.JobItem
		if err := rows.Scan(
			&it.EncryptJobID, &it.SecurityID, &it.LID, &it.JobName, &it.SalaryDesc, &it.CityName, &it.AreaDistrict,
			&it.BrandName, &it.BrandScaleName, &it.BrandIndustry, &it.ExperienceName, &it.DegreeName,
			&it.Labels, &it.BossName, &it.BossTitle, &it.ActiveTimeDesc, &it.PostDescription, &it.Address,
			&it.CrawledAt, &it.Source,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func vectorLiteral(v []float32) string {
	parts := make([]string, 0, len(v))
	for _, x := range v {
		parts = append(parts, fmt.Sprintf("%f", x))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (s *JobService) UpdateEmbedding(ctx context.Context, req models.UpdateEmbeddingRequest) error {
	if req.EncryptJobID == "" || len(req.Embedding) == 0 {
		return fmt.Errorf("encryptJobId and embedding required")
	}
	vec := vectorLiteral(req.Embedding)
	_, err := s.pool.Exec(ctx, `UPDATE jobs SET embedding = $2::vector, updated_at = NOW() WHERE encrypt_job_id = $1`, req.EncryptJobID, vec)
	return err
}

func (s *JobService) SimilarJobs(ctx context.Context, req models.SimilarRequest) ([]models.JobItem, error) {
	if len(req.Embedding) == 0 {
		return nil, fmt.Errorf("embedding required")
	}
	if req.TopK <= 0 || req.TopK > 100 {
		req.TopK = 10
	}

	vec := vectorLiteral(req.Embedding)
	base := `
SELECT encrypt_job_id, security_id, lid, job_name, salary_desc, city_name, area_district,
       brand_name, brand_scale_name, brand_industry, experience_name, degree_name,
       labels, boss_name, boss_title, active_time_desc, post_description, address,
       crawled_at, source
FROM jobs
WHERE embedding IS NOT NULL`
	args := []any{vec}
	idx := 2
	if req.City != "" {
		base += fmt.Sprintf(" AND city_name = $%d", idx)
		args = append(args, req.City)
		idx++
	}
	if req.Brand != "" {
		base += fmt.Sprintf(" AND brand_name ILIKE $%d", idx)
		args = append(args, "%"+req.Brand+"%")
		idx++
	}
	base += fmt.Sprintf(" ORDER BY embedding <=> $1::vector LIMIT $%d", idx)
	args = append(args, req.TopK)

	rows, err := s.pool.Query(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.JobItem, 0, req.TopK)
	for rows.Next() {
		var it models.JobItem
		if err := rows.Scan(
			&it.EncryptJobID, &it.SecurityID, &it.LID, &it.JobName, &it.SalaryDesc, &it.CityName, &it.AreaDistrict,
			&it.BrandName, &it.BrandScaleName, &it.BrandIndustry, &it.ExperienceName, &it.DegreeName,
			&it.Labels, &it.BossName, &it.BossTitle, &it.ActiveTimeDesc, &it.PostDescription, &it.Address,
			&it.CrawledAt, &it.Source,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
