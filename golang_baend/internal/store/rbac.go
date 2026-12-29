package store

import (
	"context"
	"fmt"
	"sort"
	"time"

	"esp32mq-backend/internal/auth"
)

type PermissionDef struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Group string `json:"group"`
}

var AllPermissions = []PermissionDef{
	{Code: "device:read", Label: "查看设备与遥测数据", Group: "设备与物联网"},
	{Code: "device:control", Label: "下发 IoT 控制指令", Group: "设备与物联网"},
	{Code: "system:user", Label: "管理用户账号", Group: "系统管理"},
	{Code: "system:role", Label: "管理角色与权限", Group: "系统管理"},
	{Code: "system:menu", Label: "管理动态菜单", Group: "系统管理"},
}

type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Enabled     bool      `json:"enabled"`
	RoleIDs     []int64   `json:"role_ids"`
	RoleCodes   []string  `json:"role_codes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserWithHash struct {
	User
	PasswordHash string
}

type Role struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	MenuIDs     []int64   `json:"menu_ids"`
	CreatedAt   time.Time `json:"created_at"`
}

type Menu struct {
	ID         int64  `json:"id"`
	ParentID   int64  `json:"parent_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Icon       string `json:"icon"`
	SortOrder  int    `json:"sort_order"`
	Permission string `json:"permission"`
	Visible    bool   `json:"visible"`
	Children   []Menu `json:"children,omitempty"`
}

type UserAccess struct {
	User        User     `json:"user"`
	Permissions []string `json:"permissions"`
	Menus       []Menu   `json:"menus"`
}

func (s *Store) SeedRBAC(ctx context.Context) error {
	// 1. 默认角色
	seedRoles := []struct {
		code string
		name string
		desc string
	}{
		{"admin", "超级管理员", "拥有全部系统管理与设备控制权限"},
		{"operator", "运维操作员", "可查看设备数据并下发 IoT 控制指令"},
		{"viewer", "只读访客", "仅可查看设备与遥测数据"},
	}
	for _, r := range seedRoles {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO roles (code, name, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (code) DO NOTHING
		`, r.code, r.name, r.desc); err != nil {
			return fmt.Errorf("seed role %s: %w", r.code, err)
		}
	}

	// 2. 默认菜单
	type seedMenu struct {
		parentCode string
		code       string
		name       string
		path       string
		icon       string
		sortOrder  int
		perm       string
	}
	menus := []seedMenu{
		{"", "dashboard", "监控总览", "/dashboard", "Odometer", 10, "device:read"},
		{"", "devices", "设备管理", "/devices", "Cpu", 20, "device:read"},
		{"", "control", "IoT 控制", "/control", "Operation", 30, "device:control"},
		{"", "system", "系统管理", "/system", "Setting", 90, ""},
		{"system", "users", "账号管理", "/system/users", "User", 91, "system:user"},
		{"system", "roles", "角色与权限", "/system/roles", "Lock", 92, "system:role"},
		{"system", "menus", "动态菜单", "/system/menus", "Menu", 93, "system:menu"},
	}

	codeToID := map[string]int64{}
	for _, m := range menus {
		var parentID int64
		if m.parentCode != "" {
			parentID = codeToID[m.parentCode]
		}
		var id int64
		err := s.pool.QueryRow(ctx, `
			INSERT INTO menus (parent_id, code, name, path, icon, sort_order, permission, visible)
			VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
			ON CONFLICT (code) DO UPDATE SET parent_id = EXCLUDED.parent_id
			RETURNING id
		`, parentID, m.code, m.name, m.path, m.icon, m.sortOrder, m.perm).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed menu %s: %w", m.code, err)
		}
		codeToID[m.code] = id
	}

	// 3. 角色默认权限与菜单映射
	roleIDs := map[string]int64{}
	rows, err := s.pool.Query(ctx, `SELECT id, code FROM roles`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var code string
		if err := rows.Scan(&id, &code); err == nil {
			roleIDs[code] = id
		}
	}
	rows.Close()

	rolePerms := map[string][]string{
		"admin":    {"device:read", "device:control", "system:user", "system:role", "system:menu"},
		"operator": {"device:read", "device:control"},
		"viewer":   {"device:read"},
	}
	roleMenuCodes := map[string][]string{
		"admin":    {"dashboard", "devices", "control", "system", "users", "roles", "menus"},
		"operator": {"dashboard", "devices", "control"},
		"viewer":   {"dashboard", "devices"},
	}

	for roleCode, perms := range rolePerms {
		rid := roleIDs[roleCode]
		if rid == 0 {
			continue
		}
		var permCount int
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM role_permissions WHERE role_id = $1`, rid).Scan(&permCount)
		if permCount == 0 {
			for _, p := range perms {
				_, _ = s.pool.Exec(ctx, `
					INSERT INTO role_permissions (role_id, perm_code) VALUES ($1, $2) ON CONFLICT DO NOTHING
				`, rid, p)
			}
		}
		var menuCount int
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM role_menus WHERE role_id = $1`, rid).Scan(&menuCount)
		if menuCount == 0 {
			for _, mc := range roleMenuCodes[roleCode] {
				if mid := codeToID[mc]; mid > 0 {
					_, _ = s.pool.Exec(ctx, `
						INSERT INTO role_menus (role_id, menu_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
					`, rid, mid)
				}
			}
		}
	}

	// 4. 默认管理员账号 admin / admin123
	var adminCount int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE username = 'admin'`).Scan(&adminCount); err != nil {
		return err
	}
	if adminCount == 0 {
		hash, err := auth.HashPassword("admin123")
		if err != nil {
			return err
		}
		var uid int64
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO users (username, password_hash, display_name, enabled)
			VALUES ('admin', $1, '系统管理员', TRUE)
			RETURNING id
		`, hash).Scan(&uid); err != nil {
			return fmt.Errorf("seed admin user: %w", err)
		}
		if rid := roleIDs["admin"]; rid > 0 {
			_, _ = s.pool.Exec(ctx, `
				INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
			`, uid, rid)
		}
	}

	return nil
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*UserWithHash, error) {
	var u UserWithHash
	err := s.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, display_name, enabled, created_at, updated_at
		FROM users
		WHERE username = $1
	`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Enabled, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserAccess(ctx context.Context, userID int64) (*UserAccess, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, username, display_name, enabled, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Enabled, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.code
		FROM roles r
		INNER JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1
		ORDER BY r.id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	isAdmin := false
	u.RoleIDs = []int64{}
	u.RoleCodes = []string{}
	for rows.Next() {
		var rid int64
		var code string
		if err := rows.Scan(&rid, &code); err == nil {
			u.RoleIDs = append(u.RoleIDs, rid)
			u.RoleCodes = append(u.RoleCodes, code)
			if code == "admin" {
				isAdmin = true
			}
		}
	}
	rows.Close()

	permSet := map[string]struct{}{}
	if isAdmin {
		for _, p := range AllPermissions {
			permSet[p.Code] = struct{}{}
		}
	} else if len(u.RoleIDs) > 0 {
		pRows, err := s.pool.Query(ctx, `
			SELECT DISTINCT perm_code FROM role_permissions WHERE role_id = ANY($1)
		`, u.RoleIDs)
		if err != nil {
			return nil, err
		}
		for pRows.Next() {
			var code string
			if err := pRows.Scan(&code); err == nil {
				permSet[code] = struct{}{}
			}
		}
		pRows.Close()
	}
	perms := make([]string, 0, len(permSet))
	for p := range permSet {
		perms = append(perms, p)
	}
	sort.Strings(perms)

	var flatMenus []Menu
	if isAdmin {
		mRows, err := s.pool.Query(ctx, `
			SELECT id, parent_id, code, name, path, icon, sort_order, permission, visible
			FROM menus
			WHERE visible = TRUE
			ORDER BY sort_order ASC, id ASC
		`)
		if err != nil {
			return nil, err
		}
		for mRows.Next() {
			var m Menu
			if err := mRows.Scan(&m.ID, &m.ParentID, &m.Code, &m.Name, &m.Path, &m.Icon, &m.SortOrder, &m.Permission, &m.Visible); err == nil {
				flatMenus = append(flatMenus, m)
			}
		}
		mRows.Close()
	} else if len(u.RoleIDs) > 0 {
		mRows, err := s.pool.Query(ctx, `
			SELECT DISTINCT m.id, m.parent_id, m.code, m.name, m.path, m.icon, m.sort_order, m.permission, m.visible
			FROM menus m
			INNER JOIN role_menus rm ON rm.menu_id = m.id
			WHERE rm.role_id = ANY($1) AND m.visible = TRUE
			ORDER BY m.sort_order ASC, m.id ASC
		`, u.RoleIDs)
		if err != nil {
			return nil, err
		}
		for mRows.Next() {
			var m Menu
			if err := mRows.Scan(&m.ID, &m.ParentID, &m.Code, &m.Name, &m.Path, &m.Icon, &m.SortOrder, &m.Permission, &m.Visible); err == nil {
				flatMenus = append(flatMenus, m)
			}
		}
		mRows.Close()
	}

	return &UserAccess{
		User:        u,
		Permissions: perms,
		Menus:       BuildMenuTree(flatMenus),
	}, nil
}

func BuildMenuTree(flat []Menu) []Menu {
	byParent := map[int64][]Menu{}
	for _, m := range flat {
		byParent[m.ParentID] = append(byParent[m.ParentID], m)
	}
	var attach func(parentID int64) []Menu
	attach = func(parentID int64) []Menu {
		children := byParent[parentID]
		if len(children) == 0 {
			return nil
		}
		sort.SliceStable(children, func(i, j int) bool {
			if children[i].SortOrder != children[j].SortOrder {
				return children[i].SortOrder < children[j].SortOrder
			}
			return children[i].ID < children[j].ID
		})
		res := make([]Menu, len(children))
		for i, c := range children {
			c.Children = attach(c.ID)
			res[i] = c
		}
		return res
	}
	roots := attach(0)
	if roots == nil {
		return []Menu{}
	}
	return roots
}

func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, username, display_name, enabled, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	byID := map[int64]*User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Enabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		u.RoleIDs = []int64{}
		u.RoleCodes = []string{}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range users {
		byID[users[i].ID] = &users[i]
	}

	rRows, err := s.pool.Query(ctx, `
		SELECT ur.user_id, r.id, r.code
		FROM user_roles ur
		INNER JOIN roles r ON r.id = ur.role_id
		ORDER BY r.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rRows.Close()
	for rRows.Next() {
		var uid, rid int64
		var code string
		if err := rRows.Scan(&uid, &rid, &code); err == nil {
			if u, ok := byID[uid]; ok {
				u.RoleIDs = append(u.RoleIDs, rid)
				u.RoleCodes = append(u.RoleCodes, code)
			}
		}
	}
	return users, nil
}

func (s *Store) CreateUser(ctx context.Context, username, passwordHash, displayName string, enabled bool, roleIDs []int64) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var uid int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, display_name, enabled)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, username, passwordHash, displayName, enabled).Scan(&uid); err != nil {
		return 0, err
	}
	for _, rid := range roleIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, uid, rid); err != nil {
			return 0, err
		}
	}
	return uid, tx.Commit(ctx)
}

func (s *Store) UpdateUser(ctx context.Context, id int64, displayName string, enabled bool, passwordHash *string, roleIDs []int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if passwordHash != nil && *passwordHash != "" {
		_, err = tx.Exec(ctx, `
			UPDATE users SET display_name = $2, enabled = $3, password_hash = $4, updated_at = NOW() WHERE id = $1
		`, id, displayName, enabled, *passwordHash)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE users SET display_name = $2, enabled = $3, updated_at = NOW() WHERE id = $1
		`, id, displayName, enabled)
	}
	if err != nil {
		return err
	}
	if roleIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, id); err != nil {
			return err
		}
		for _, rid := range roleIDs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
			`, id, rid); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

func (s *Store) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, code, name, description, created_at
		FROM roles
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make([]Role, 0)
	byID := map[int64]*Role{}
	for rows.Next() {
		var r Role
		if err := rows.Scan(&r.ID, &r.Code, &r.Name, &r.Description, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.Permissions = []string{}
		r.MenuIDs = []int64{}
		roles = append(roles, r)
	}
	for i := range roles {
		byID[roles[i].ID] = &roles[i]
	}

	pRows, err := s.pool.Query(ctx, `SELECT role_id, perm_code FROM role_permissions ORDER BY perm_code ASC`)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()
	for pRows.Next() {
		var rid int64
		var code string
		if err := pRows.Scan(&rid, &code); err == nil {
			if r, ok := byID[rid]; ok {
				r.Permissions = append(r.Permissions, code)
			}
		}
	}

	mRows, err := s.pool.Query(ctx, `SELECT role_id, menu_id FROM role_menus ORDER BY menu_id ASC`)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()
	for mRows.Next() {
		var rid, mid int64
		if err := mRows.Scan(&rid, &mid); err == nil {
			if r, ok := byID[rid]; ok {
				r.MenuIDs = append(r.MenuIDs, mid)
			}
		}
	}

	return roles, nil
}

func (s *Store) CreateRole(ctx context.Context, code, name, desc string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO roles (code, name, description) VALUES ($1, $2, $3) RETURNING id
	`, code, name, desc).Scan(&id)
	return id, err
}

func (s *Store) UpdateRole(ctx context.Context, id int64, name, desc string) error {
	_, err := s.pool.Exec(ctx, `UPDATE roles SET name = $2, description = $3 WHERE id = $1`, id, name, desc)
	return err
}

func (s *Store) UpdateRoleGrants(ctx context.Context, id int64, permissions []string, menuIDs []int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, id); err != nil {
		return err
	}
	for _, p := range permissions {
		if _, err := tx.Exec(ctx, `
			INSERT INTO role_permissions (role_id, perm_code) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, id, p); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM role_menus WHERE role_id = $1`, id); err != nil {
		return err
	}
	for _, mid := range menuIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO role_menus (role_id, menu_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, id, mid); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteRole(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM roles WHERE id = $1 AND code <> 'admin'`, id)
	return err
}

func (s *Store) ListMenusFlat(ctx context.Context) ([]Menu, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, parent_id, code, name, path, icon, sort_order, permission, visible
		FROM menus
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Menu, 0)
	for rows.Next() {
		var m Menu
		if err := rows.Scan(&m.ID, &m.ParentID, &m.Code, &m.Name, &m.Path, &m.Icon, &m.SortOrder, &m.Permission, &m.Visible); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) CreateMenu(ctx context.Context, m Menu) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO menus (parent_id, code, name, path, icon, sort_order, permission, visible)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, m.ParentID, m.Code, m.Name, m.Path, m.Icon, m.SortOrder, m.Permission, m.Visible).Scan(&id)
	return id, err
}

func (s *Store) UpdateMenu(ctx context.Context, m Menu) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE menus
		SET parent_id = $2, code = $3, name = $4, path = $5, icon = $6, sort_order = $7, permission = $8, visible = $9
		WHERE id = $1
	`, m.ID, m.ParentID, m.Code, m.Name, m.Path, m.Icon, m.SortOrder, m.Permission, m.Visible)
	return err
}

func (s *Store) DeleteMenu(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM menus WHERE id = $1 OR parent_id = $1`, id)
	return err
}
