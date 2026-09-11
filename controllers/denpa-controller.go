package controller

import (
	"chatapp/base/appconfig"
	service "chatapp/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DenpaController struct {
	denpaService service.DenpaService
	s3Service    service.S3Service
}

func (c *DenpaController) HandleDenpa(ctx *gin.Context) {
	denpas := c.denpaService.FindAll()
	ctx.JSON(http.StatusOK, denpas)
}

func (c *DenpaController) HandleListDir(ctx *gin.Context) {
	path := ctx.Param("path")
	fmt.Println(path)
	lsdir, err := c.s3Service.ListDir(fmt.Sprintf("denpa%s/", path))
	if err != nil {
		ctx.JSON(500, err)
		return
	}
	ctx.JSON(200, lsdir)
}

func (c *DenpaController) HandleListDirRecur(ctx *gin.Context) {
	tree, err := c.s3Service.ListDirRecur()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, tree)
}

func NewDenpaController(router *gin.RouterGroup, config *appconfig.Config, userService service.UserService) *DenpaController {
	c := DenpaController{
		denpaService: service.NewDenpaService(config),
		s3Service:    service.NewS3Service(config),
	}

	router.GET("/denpa", c.HandleListDir)
	router.GET("/denpa/*path", c.HandleListDir)
	router.GET("/denpatree", c.HandleListDirRecur)
	router.Static("/denpas/", "denpa")

	return &c
}
