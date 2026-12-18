//go:build tools
// +build tools

package tools

import (
_ "entgo.io/ent"
_ "github.com/gin-gonic/gin"
_ "github.com/golang-jwt/jwt/v5"
_ "github.com/google/uuid"
_ "github.com/joho/godotenv"
_ "github.com/swaggo/files"
_ "github.com/swaggo/gin-swagger"
_ "golang.org/x/crypto/bcrypt"
)
