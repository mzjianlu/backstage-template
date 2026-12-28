package dao

import (
	fileDao "server/internal/dao/file"
	loginLogDao "server/internal/dao/loginLog"
	menuDao "server/internal/dao/menu"
	operationLogDao "server/internal/dao/operationLog"
	permissionDao "server/internal/dao/permission"
	roleDao "server/internal/dao/role"
	roleMenuDao "server/internal/dao/roleMenu"
	rolePermissionDao "server/internal/dao/rolePermission"
	userDao "server/internal/dao/user"
	userRoleDao "server/internal/dao/userRole"
	"server/internal/model"
	"github.com/mzjianlu/go-redis/client"
)

// CacheKeyPrefix 共用缓存前缀 Key。
const CacheKeyPrefix = "SQL:"

// Dao 按 model 划分的数据访问入口。
type Dao struct {
	User           *userDao.Dao
	File           *fileDao.Dao
	LoginLog       *loginLogDao.Dao
	OperationLog   *operationLogDao.Dao
	Role           *roleDao.Dao
	Permission     *permissionDao.Dao
	Menu           *menuDao.Dao
	UserRole       *userRoleDao.Dao
	RoleMenu       *roleMenuDao.Dao
	RolePermission *rolePermissionDao.Dao
}

// New 基于 ent Client 与 Redis 客户端构造各 model 的 Dao。
func New(ent *model.Client, rdb *client.Cache) *Dao {
	return &Dao{
		User:           userDao.New(ent, rdb, CacheKeyPrefix),
		File:           fileDao.New(ent, rdb, CacheKeyPrefix),
		LoginLog:       loginLogDao.New(ent, rdb, CacheKeyPrefix),
		OperationLog:   operationLogDao.New(ent, rdb, CacheKeyPrefix),
		Role:           roleDao.New(ent, rdb, CacheKeyPrefix),
		Permission:     permissionDao.New(ent, rdb, CacheKeyPrefix),
		Menu:           menuDao.New(ent, rdb, CacheKeyPrefix),
		UserRole:       userRoleDao.New(ent, rdb, CacheKeyPrefix),
		RoleMenu:       roleMenuDao.New(ent, rdb, CacheKeyPrefix),
		RolePermission: rolePermissionDao.New(ent, rdb, CacheKeyPrefix),
	}
}
