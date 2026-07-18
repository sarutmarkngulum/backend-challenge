// adapter/repository/mongodb_user_repository.go
package repository

import (
	"backend-challenge/internal/core/apperrors"
	"backend-challenge/internal/core/domain"
	"backend-challenge/internal/core/ports"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// mongoUserDoc คือ Database Model/DTO (ใช้ภายใน Adapter นี้เท่านั้น)
type mongoUserDoc struct {
	ID        bson.ObjectID `bson:"_id,omitempty"` // ให้ MongoDB Gen ID ให้
	Name      string        `bson:"name"`
	Email     string        `bson:"email"`
	Password  string        `bson:"password"`
	CreatedAt time.Time     `bson:"created_at"`
}

type mongoUserRepository struct {
	collection *mongo.Collection
}

func NewMongoUserRepository(db *mongo.Database) ports.UserRepository {
	repo := &mongoUserRepository{
		collection: db.Collection("users"),
	}
	repo.createUniqueEmailIndex()
	return repo
}

// Save รับ Domain Entity เข้ามาจาก Service
func (r *mongoUserRepository) Save(ctx context.Context, user *domain.User) error {
	// 1. [Entity -> DB Model] แปลง Entity ให้กลายเป็น Model ที่เหมาะสมกับ MongoDB
	doc := mongoUserDoc{
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.Password,
		CreatedAt: user.CreatedAt,
	}

	// 2. บันทึกลง Database
	res, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return apperrors.ErrEmailAlreadyExists
		}
		return err
	}

	// 3. [DB Model -> Entity] ดึงค่า ID ที่ถูก Gen ใหม่แปลงเป็น String แล้วอัปเดตกลับไปที่ Entity
	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		user.ID = oid.Hex()
	}

	return nil
}
func (r *mongoUserRepository) GetUser(ctx context.Context) ([]*domain.User, error) {

	// 2. ค้นหาข้อมูลทั้งหมด (bson.M{} คือการไม่ใส่เงื่อนไข = เอาทั้งหมด)
	res, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer res.Close(ctx)

	var docs []mongoUserDoc
	// 3. ดึงข้อมูลทั้งหมดใส่ใน docs
	if err = res.All(ctx, &docs); err != nil {
		return nil, err
	}

	users := make([]*domain.User, 0, len(docs))

	// 5. วนลูปแปลง Database Model เป็น Domain Entity
	for _, doc := range docs {
		users = append(users, &domain.User{
			ID:        doc.ID.Hex(),
			Name:      doc.Name,
			Email:     doc.Email,
			Password:  doc.Password,
			CreatedAt: doc.CreatedAt,
		})
	}

	return users, nil
}

func (r *mongoUserRepository) GetUserById(ctx context.Context, id string) (*domain.User, error) {
	// 1. แปลง string ID ให้เป็น ObjectID ของ MongoDB
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, apperrors.ErrInvalidIDFormat
	}

	var doc mongoUserDoc

	// 2. ค้นหาข้อมูลด้วย _id
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}

	// 🌟 3. คืนค่าและแปลง Database Model เป็น Domain Entity ไปในตัวเลย (ลดบรรทัดโค้ด)
	return &domain.User{
		ID:        doc.ID.Hex(),
		Name:      doc.Name,
		Email:     doc.Email,
		Password:  doc.Password,
		CreatedAt: doc.CreatedAt,
	}, nil
}

func (r *mongoUserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {

	var doc mongoUserDoc
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}

	return &domain.User{
		ID:        doc.ID.Hex(),
		Name:      doc.Name,
		Email:     doc.Email,
		Password:  doc.Password,
		CreatedAt: doc.CreatedAt,
	}, nil
}

func (r *mongoUserRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	objectID, err := bson.ObjectIDFromHex(user.ID)
	if err != nil {
		return apperrors.ErrInvalidIDFormat
	}

	set := bson.M{
		"updated_at": time.Now(),
	}
	if user.Name != "" {
		set["name"] = user.Name
	}
	if user.Email != "" {
		set["email"] = user.Email
	}

	update := bson.M{"$set": set}

	res, err := r.collection.UpdateByID(ctx, objectID, update)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return apperrors.ErrEmailAlreadyExists
		}
		return err
	}

	if res.MatchedCount == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

func (r *mongoUserRepository) DeleteUser(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return apperrors.ErrInvalidIDFormat
	}

	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

func (r *mongoUserRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{})
}

func (r *mongoUserRepository) createUniqueEmailIndex() {
	indexModel := mongo.IndexModel{
		Keys:    bson.M{"email": 1},
		Options: options.Index().SetUnique(true),
	}
	_, _ = r.collection.Indexes().CreateOne(context.TODO(), indexModel)
}
