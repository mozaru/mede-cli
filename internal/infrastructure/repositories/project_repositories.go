package repositories

import (
	"database/sql"
	"errors"

	"github.com/mozaru/mede-cli/internal/domain/entities"
	"github.com/mozaru/mede-cli/internal/domain/interfaces"
)

type ProjectRepository struct {
	uow interfaces.IUnitOfWork
}

func NewProjectRepository(uow interfaces.IUnitOfWork) *ProjectRepository {
	return &ProjectRepository{uow: uow}
}

func (r *ProjectRepository) GetFirst() (*entities.Project, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, name, COALESCE(rootProjectPath,''), COALESCE(docsRootPath,''), COALESCE(documentationLanguage,''), createdAt, updatedAt FROM Project ORDER BY id ASC LIMIT 1`)
	var p entities.Project
	if err := row.Scan(&p.ID, &p.Name, &p.RootProjectPath, &p.DocsRootPath, &p.DocumentationLanguage, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepository) GetByID(id int64) (*entities.Project, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, name, COALESCE(rootProjectPath,''), COALESCE(docsRootPath,''), COALESCE(documentationLanguage,''), createdAt, updatedAt FROM Project WHERE id = ?`, id)
	var p entities.Project
	if err := row.Scan(&p.ID, &p.Name, &p.RootProjectPath, &p.DocsRootPath, &p.DocumentationLanguage, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepository) Insert(p entities.Project) (entities.Project, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO Project (name, rootProjectPath, docsRootPath, documentationLanguage, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?)`,
		p.Name, p.RootProjectPath, p.DocsRootPath, p.DocumentationLanguage, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return p, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return p, err
	}
	p.ID = id
	return p, nil
}

func (r *ProjectRepository) Update(p entities.Project) error {
	_, err := r.uow.Executor().Exec(
		`UPDATE Project SET name = ?, rootProjectPath = ?, docsRootPath = ?, documentationLanguage = ?, updatedAt = ? WHERE id = ?`,
		p.Name, p.RootProjectPath, p.DocsRootPath, p.DocumentationLanguage, p.UpdatedAt, p.ID,
	)
	return err
}

type ProjectConfigRepository struct {
	uow interfaces.IUnitOfWork
}

func NewProjectConfigRepository(uow interfaces.IUnitOfWork) *ProjectConfigRepository {
	return &ProjectConfigRepository{uow: uow}
}

func (r *ProjectConfigRepository) GetCurrent(projectID int64) (*entities.ProjectConfig, error) {
	row := r.uow.Executor().QueryRow(`SELECT id, projectId, COALESCE(medeConfigPath,''), COALESCE(hashContent,''), COALESCE(content,''), createdAt, updatedAt FROM ProjectConfig WHERE projectId = ? ORDER BY id DESC LIMIT 1`, projectID)
	var c entities.ProjectConfig
	if err := row.Scan(&c.ID, &c.ProjectID, &c.MedeConfigPath, &c.HashContent, &c.Content, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *ProjectConfigRepository) Insert(c entities.ProjectConfig) (entities.ProjectConfig, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO ProjectConfig (projectId, medeConfigPath, hashContent, content, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ProjectID, c.MedeConfigPath, c.HashContent, c.Content, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return c, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return c, err
	}
	c.ID = id
	return c, nil
}

func (r *ProjectConfigRepository) Update(c entities.ProjectConfig) error {
	_, err := r.uow.Executor().Exec(
		`UPDATE ProjectConfig SET medeConfigPath = ?, hashContent = ?, content = ?, updatedAt = ? WHERE id = ?`,
		c.MedeConfigPath, c.HashContent, c.Content, c.UpdatedAt, c.ID,
	)
	return err
}

type LlmProfileRepository struct {
	uow interfaces.IUnitOfWork
}

func NewLlmProfileRepository(uow interfaces.IUnitOfWork) *LlmProfileRepository {
	return &LlmProfileRepository{uow: uow}
}

func (r *LlmProfileRepository) List(projectID int64) ([]entities.LlmProfile, error) {
	rows, err := r.uow.Executor().Query(`SELECT id, projectId, profileName, provider, model, endpoint, apiKeyEnv, temperature, maxTokens, timeoutMs, COALESCE(retryJson,''), active FROM LlmProfile WHERE projectId = ? ORDER BY id ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []entities.LlmProfile
	for rows.Next() {
		var p entities.LlmProfile
		var temp sql.NullFloat64
		var maxTok, timeout sql.NullInt64
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.ProfileName, &p.Provider, &p.Model, &p.Endpoint, &p.ApiKeyEnv, &temp, &maxTok, &timeout, &p.RetryJson, &p.Active); err != nil {
			return nil, err
		}
		if temp.Valid {
			v := temp.Float64
			p.Temperature = &v
		}
		if maxTok.Valid {
			v := int(maxTok.Int64)
			p.MaxTokens = &v
		}
		if timeout.Valid {
			v := int(timeout.Int64)
			p.TimeoutMs = &v
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *LlmProfileRepository) Insert(p entities.LlmProfile) (entities.LlmProfile, error) {
	res, err := r.uow.Executor().Exec(
		`INSERT INTO LlmProfile (projectId, profileName, provider, model, endpoint, apiKeyEnv, temperature, maxTokens, timeoutMs, retryJson, active) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ProjectID, p.ProfileName, p.Provider, p.Model, p.Endpoint, p.ApiKeyEnv, p.Temperature, p.MaxTokens, p.TimeoutMs, p.RetryJson, p.Active,
	)
	if err != nil {
		return p, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return p, err
	}
	p.ID = id
	return p, nil
}

func (r *LlmProfileRepository) DeleteByProject(projectID int64) error {
	_, err := r.uow.Executor().Exec(`DELETE FROM LlmProfile WHERE projectId = ?`, projectID)
	return err
}
