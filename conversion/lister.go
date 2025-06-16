package conversion

import (
	"strconv"

	"gitlab.com/tathkarah/tk-backend-sdk/sdk"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currencyconversion"
	global "gitlab.com/tathkarah/tk-backend-sdk/workflow/wf-functions"

	"entgo.io/ent/dialect/sql"
	"github.com/gofiber/fiber/v2"
	zlog "github.com/rs/zerolog/log"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
)

func listAllData(c *fiber.Ctx) error {
	log := zlog.Logger.With().Logger()

	client := client.GetClient()

	slimit := c.Query("limit", "30")
	soffset := c.Query("offset", "0")
	log.Debug().Str("limit", slimit).Str("offset", soffset).Msg("limit and offset provided")

	limit, err := strconv.Atoi(slimit)
	if err != nil {
		log.Error().Err(err).Msg("error converting limit")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	offset, err := strconv.Atoi(soffset)
	if err != nil {
		log.Error().Err(err).Msg("error converting offset")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	var v []struct {
		Count int
	}

	err = client.CurrencyConversion.Query().Aggregate(sdk.Count()).Scan(c.Context(), &v)
	if err != nil {
		log.Error().Err(err).Msg("error while finding count")
		return c.Status(500).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	count := v[0].Count

	data, err := client.CurrencyConversion.Query().Order(
		currencyconversion.ByModifiedAt(
			sql.OrderDesc(),
		),
	).Limit(limit).Offset(offset).All(c.Context())
	if err != nil {
		log.Error().Err(err).Msg("error while fetching data")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	encryptedTableName, err := global.EncryptTableName(TableName)
	if err != nil {
		log.Error().Err(err).Msg("error encrypting table name")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
		Hash:    encryptedTableName,
		Results: common.ResultModel{
			Data:  data,
			Count: count,
			Limit: limit,
		},
	})
}
