package publicrouter

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BloomHealthApp/bloom-health-service/pkg/di"
	"github.com/BloomHealthApp/bloom-health-service/pkg/utils"
)

// HandleListBlocks is GET /v1/blocks: the people the caller has blocked.
func HandleListBlocks(c *gin.Context) {
	ctx := c.Request.Context()
	resp, herr := di.AppLogic.GetConnectionService().Blocks(ctx, utils.GetActor(ctx))
	if herr != nil {
		utils.RespondError(c, herr)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// HandleBlockUser is PUT /v1/blocks/:userId (204, also when already blocked).
func HandleBlockUser(c *gin.Context) {
	ctx := c.Request.Context()
	if herr := di.AppLogic.GetConnectionService().Block(ctx, utils.GetActor(ctx), c.Param("userId")); herr != nil {
		utils.RespondError(c, herr)
		return
	}
	c.Status(http.StatusNoContent)
}

// HandleUnblockUser is DELETE /v1/blocks/:userId (204, also when not blocked).
func HandleUnblockUser(c *gin.Context) {
	ctx := c.Request.Context()
	if herr := di.AppLogic.GetConnectionService().Unblock(ctx, utils.GetActor(ctx), c.Param("userId")); herr != nil {
		utils.RespondError(c, herr)
		return
	}
	c.Status(http.StatusNoContent)
}
