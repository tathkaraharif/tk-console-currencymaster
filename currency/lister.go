package currency

import (
	"strconv"

	"gitlab.com/tathkarah/tk-backend-sdk/sdk"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/country"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currency"

	"entgo.io/ent/dialect/sql"
	"github.com/gofiber/fiber/v2"
	zlog "github.com/rs/zerolog/log"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
)

type CurrencyFilterModel struct {
	Code        string `json:"code"`
	EnglishName string `json:"en_name"`
	ArabicName  string `json:"ar_name"`
	Symbol      string `json:"symbol"`
}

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

	err = client.Currency.Query().Aggregate(sdk.Count()).Scan(c.Context(), &v)
	if err != nil {
		log.Error().Err(err).Msg("error while finding count")
		return c.Status(500).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	count := v[0].Count

	data, err := client.Currency.Query().Where(currency.IsActive(true)).Order(
		currency.ByModifiedAt(
			sql.OrderDesc(),
		),
	).WithFromConversions().WithToConversions().Limit(limit).Offset(offset).All(c.Context())
	if err != nil {
		log.Error().Err(err).Msg("error while fetching data")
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

func listAllDataWithFilter(c *fiber.Ctx) error {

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

	var filters []*sql.Predicate
	key := c.Query("key", "")
	if key != "" {
		log.Debug().Str("search-key", key).Msg("listing based on filter")
		filters = append(filters, sql.ContainsFold(currency.FieldArName, key))
		filters = append(filters, sql.ContainsFold(currency.FieldEnName, key))
		filters = append(filters, sql.ContainsFold(currency.FieldCode, key))
		filters = append(filters, sql.ContainsFold(currency.FieldSymbol, key))
	} else {
		log.Debug().Str("search-key", key).Msg("listing not based on filter")
	}

	var v []struct {
		Count int
	}

	err = client.Currency.Query().Where(func(s *sql.Selector) {
		s.Where(sql.Or(filters...))
	}).Aggregate(sdk.Count()).Scan(c.Context(), &v)
	if err != nil {
		log.Error().Err(err).Msg("error while finding count")
		return c.Status(500).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	count := v[0].Count

	data, err := client.Currency.Query().Where(func(s *sql.Selector) {
		s.Where(sql.Or(filters...))
	}).Where(currency.IsActive(true)).Order(
		currency.ByModifiedAt(
			sql.OrderDesc(),
		),
	).WithFromConversions(
		func(ccq *sdk.CurrencyConversionQuery) {
			ccq.WithFromCurrency(func(cq *sdk.CurrencyQuery) {
				cq.Select(currency.FieldID, currency.FieldEnName)
			}).WithToCurrency(func(cq *sdk.CurrencyQuery) {
				cq.Select(currency.FieldID, currency.FieldEnName)
			})
		}).
		WithToConversions(func(ccq *sdk.CurrencyConversionQuery) {
			ccq.WithFromCurrency(func(cq *sdk.CurrencyQuery) {
				cq.Select(currency.FieldID, currency.FieldEnName)
			}).WithToCurrency(func(cq *sdk.CurrencyQuery) {
				cq.Select(currency.FieldID, currency.FieldEnName)
			})
		}).
		WithCountry(func(cq *sdk.CountryQuery) { cq.Select(country.FieldID, country.FieldEnName) }).
		Limit(limit).Offset(offset).All(c.Context())
	if err != nil {
		log.Error().Err(err).Msg("error while fetching data")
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
