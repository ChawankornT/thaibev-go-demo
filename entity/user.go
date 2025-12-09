package entity

import "time"

type UserID int64

type User struct {
    ID        UserID
    Email     string
    Name      string
    CreatedAt time.Time
    UpdatedAt time.Time
}
