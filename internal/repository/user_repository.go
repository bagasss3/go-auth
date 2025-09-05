package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bagasss3/go-auth/internal/config"
	"github.com/bagasss3/go-auth/internal/infrastructure/cache"
	"github.com/bagasss3/go-auth/pkg/model"
	"github.com/oklog/ulid/v2"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type userRepository struct {
	db    *gorm.DB
	cache cache.Cache
}

func NewUserRepository(db *gorm.DB, cache cache.Cache) model.UserRepository {
	return &userRepository{
		db:    db,
		cache: cache,
	}
}

func (r *userRepository) FindByID(ctx context.Context, id ulid.ULID) (*model.User, error) {
	var user model.User

	key := fmt.Sprintf("%s:%s", model.UserKey, id.String())
	if err := r.cache.Get(ctx, key, &user); err == nil {
		return &user, nil
	}

	err := r.db.WithContext(ctx).Where("id = ?", id.String()).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		log.Error(err)
		return nil, err
	}

	err = r.cache.Set(ctx, key, &user, config.RedisExpired())
	if err != nil {
		log.Error(err)
	}

	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User

	key := fmt.Sprintf("%s:email:%s", model.UserKey, email)
	if err := r.cache.Get(ctx, key, &user); err == nil {
		return &user, nil
	}

	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		log.Error(err)
		return nil, err
	}

	err = r.cache.Set(ctx, key, &user, config.RedisExpired())
	if err != nil {
		log.Error(err)
	}

	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *model.User) (*model.User, error) {
	user.ID = ulid.Make()
	now := time.Now().Unix()
	user.CreatedAt = now
	user.UpdatedAt = now

	err := r.db.WithContext(ctx).Create(user).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User, id ulid.ULID) (*model.User, error) {
	user.UpdatedAt = time.Now().Unix()

	err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id.String()).Updates(user).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}

	key := fmt.Sprintf("%s:%s", model.UserKey, id.String())
	err = r.cache.Delete(ctx, key)
	if err != nil {
		log.Error(err)
	}

	updatedUser := &model.User{}
	err = r.db.WithContext(ctx).Where("id = ?", id.String()).First(updatedUser).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}

	// Also clear email cache if email was updated
	if user.Email != "" {
		emailKey := fmt.Sprintf("%s:email:%s", model.UserKey, user.Email)
		err = r.cache.Delete(ctx, emailKey)
		if err != nil {
			log.Error(err)
		}
	}

	return updatedUser, nil
}

func (r *userRepository) FindAll(ctx context.Context) ([]*model.User, error) {
	var users []*model.User

	err := r.db.WithContext(ctx).Find(&users).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return users, nil
}

func (r *userRepository) Delete(ctx context.Context, id ulid.ULID) error {
	err := r.db.WithContext(ctx).Where("id = ?", id.String()).Delete(&model.User{}).Error
	if err != nil {
		log.Error(err)
		return err
	}

	key := fmt.Sprintf("%s:%s", model.UserKey, id.String())
	err = r.cache.Delete(ctx, key)
	if err != nil {
		log.Error(err)
	}

	return nil
}

func (r *userRepository) PluckAllBy(ctx context.Context, pagination model.Pagination, conditions []*model.GormWhere) ([]ulid.ULID, error) {
	var result []ulid.ULID
	query := r.db.WithContext(ctx).Model(&model.User{})
	
	if pagination.Page != 0 && pagination.Limit != 0 {
		query = query.Offset((pagination.Page - 1) * pagination.Limit).Limit(pagination.Limit)
	}
	
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}
	
	if len(pagination.OrderFields) > 0 {
		for _, field := range pagination.OrderFields {
			query = query.Order(fmt.Sprintf("%s %s", field, pagination.GetOrder()))
		}
	} else {
		query = query.Order(fmt.Sprintf("created_at %s", pagination.GetOrder()))
	}

	err := query.Pluck("id", &result).Error
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return result, nil
}

func (r *userRepository) FindAllByIDs(ctx context.Context, ids []ulid.ULID) ([]*model.User, error) {
	var wg sync.WaitGroup
	resChan := make(chan struct {
		id  ulid.ULID
		obj *model.User
	}, len(ids))
	errChan := make(chan error, len(ids))

	for _, id := range ids {
		wg.Add(1)
		go func(id ulid.ULID) {
			defer wg.Done()

			data, err := r.FindByID(ctx, id)
			if err != nil {
				errChan <- err
				return
			}
			if data != nil {
				resChan <- struct {
					id  ulid.ULID
					obj *model.User
				}{id: id, obj: data}
			}
		}(id)
	}

	wg.Wait()
	close(resChan)
	close(errChan)

	var errors []error
	for e := range errChan {
		errors = append(errors, e)
	}
	if len(errors) > 0 {
		log.Error(fmt.Errorf("errors occurred: %v", errors))
		return nil, fmt.Errorf("errors occurred: %v", errors)
	}

	dataMap := make(map[ulid.ULID]*model.User)
	for item := range resChan {
		dataMap[item.id] = item.obj
	}

	var results []*model.User
	for _, id := range ids {
		if item, ok := dataMap[id]; ok {
			results = append(results, item)
		}
	}

	return results, nil
}
