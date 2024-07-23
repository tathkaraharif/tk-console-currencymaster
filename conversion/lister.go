package conversion

import (
	"strconv"

	"gitlab.com/tathkarah/tk-backend-sdk/sdk"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currencyconversion"

	"entgo.io/ent/dialect/sql"
	"github.com/gofiber/fiber/v2"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
)

func listAllData(c *fiber.Ctx) error {
	client := client.GetClient()

	limit, err := strconv.Atoi(c.Query("limit", "30"))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil {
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
		return c.Status(500).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	count := v[0].Count

	data, err := client.CurrencyConversion.Query().Where(currencyconversion.IsActive(true)).Order(
		currencyconversion.ByModifiedAt(
			sql.OrderDesc(),
		),
	).Limit(limit).Offset(offset).All(c.Context())
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
		Results: common.ResultModel{
			Data:  data,
			Count: count,
			Limit: limit,
		},
	})
}
