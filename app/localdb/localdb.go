package localdb

import (
	common "access-manager-api/app/common"
	"fmt"
	"net/http"
)

type DB struct {
	path string
	data map[string]common.Pool
}

var db *DB

func NewClientFromCredentials(config common.LocalDBConfig, username common.Username, password string) (common.Backend, int, error) {
	if db != nil {
		return *db, http.StatusOK, nil
	} else {
		// load localdb if this is the first time
		db = &DB{}
		err := db.load(config.Path)
		if err != nil {
			return *db, http.StatusInternalServerError, err
		} else {
			return *db, http.StatusOK, nil
		}
	}
}

func (localdb DB) GetPool(poolname common.Poolname) (common.Pool, []common.Group, int, error) {
	pool, ok := localdb.data[poolname]
	pool.Config = localdb.data[poolname]
	if !ok {
		return pool, []common.Group{}, http.StatusNotFound, fmt.Errorf("localdb pool %s does not exist", poolname)
	}
	return pool, []common.Group{}, http.StatusOK, nil
}

func (localdb DB) GetAllPoolnames() ([]common.Poolname, int, error) {
	poolnames := []common.Poolname{}
	for poolname := range localdb.data {
		poolnames = append(poolnames, poolname)
	}
	return poolnames, http.StatusOK, nil
}

func (localdb DB) NewPool(poolname common.Poolname, pool common.Pool) (int, error) {
	_, ok := localdb.data[poolname]
	if ok {
		return http.StatusBadRequest, fmt.Errorf("localdb pool %s already exists", poolname)
	}
	localdb.data[poolname] = pool
	err := localdb.save()
	if err != nil {
		return http.StatusInternalServerError, err
	} else {
		return http.StatusOK, nil
	}
}

func (localdb DB) ModPool(poolname common.Poolname, pool common.Pool) (int, error) {
	_, ok := localdb.data[poolname]
	if !ok {
		return http.StatusBadRequest, fmt.Errorf("localdb pool %s does not exist", poolname)
	}
	old_pool := localdb.data[poolname]
	MergeNonZero(&old_pool, &pool)
	localdb.data[poolname] = old_pool // old_pool is a copy, store the merged pool back
	err := localdb.save()
	if err != nil {
		return http.StatusInternalServerError, err
	} else {
		return http.StatusOK, nil
	}
}

func (localdb DB) DelPool(poolname common.Poolname) (int, error) {
	_, ok := localdb.data[poolname]
	if !ok {
		return http.StatusBadRequest, fmt.Errorf("localdb pool %s does not exist", poolname)
	}
	delete(localdb.data, poolname)
	err := localdb.save()
	if err != nil {
		return http.StatusInternalServerError, err
	} else {
		return http.StatusOK, nil
	}
}

func (localdb DB) NewGroup(groupname common.Groupname, group common.Group) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) ModGroup(groupname common.Groupname, group common.Group) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) GetGroup(groupname common.Groupname) (common.Group, []common.User, int, error) {
	return common.Group{}, []common.User{}, http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) GetAllGroupnames() ([]common.Groupname, int, error) {
	return []common.Groupname{}, http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) DelGroup(groupname common.Groupname) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) AddGroupToPool(groupname common.Groupname, poolname common.Poolname) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) DelGroupFromPool(groupname common.Groupname, poolname common.Poolname) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement groups")
}

func (localdb DB) NewUser(username common.Username, user common.User) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) ModUser(username common.Username, user common.User) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) GetUser(username common.Username) (common.User, int, error) {
	return common.User{}, http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) GetAllUsernames() ([]common.Username, int, error) {
	return []common.Username{}, http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) DelUser(username common.Username) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) AddUserToGroup(username common.Username, groupname common.Groupname) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}

func (localdb DB) DelUserFromGroup(username common.Username, groupname common.Groupname) (int, error) {
	return http.StatusNotImplemented, fmt.Errorf("localdb does not implement users")
}
