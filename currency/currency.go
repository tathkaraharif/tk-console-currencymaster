package currency

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	zlog "github.com/rs/zerolog/log"
	"gitlab.com/tathkarah/tk-backend-sdk/audit"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	commonhelpers "gitlab.com/tathkarah/tk-backend-sdk/common/helpers"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
	"gitlab.com/tathkarah/tk-backend-sdk/common/validator"
	"gitlab.com/tathkarah/tk-backend-sdk/notify"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/country"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currency"
	global "gitlab.com/tathkarah/tk-backend-sdk/workflow/wf-functions"
)

const CurrencyIdentifier string = "currency"

type CurrencyModel struct {
	Code      string `json:"code,omitempty" validate:"required"`      // Required field
	EnName    string `json:"enName,omitempty" validate:"required"`    // Required field
	ArName    string `json:"arName,omitempty"`                        // Optional field
	Symbol    string `json:"symbol,omitempty"`                        // Optional field
	Precision int    `json:"precision,omitempty"`                     // Optional field
	CountryID int    `json:"countryId,omitempty" validate:"required"` // Required field
	Docstatus string `json:"docstatus,omitempty"`                     // Optional field
	DocType   string `json:"doctype,omitempty"`                       // Optional field
	IsActive  bool   `json:"isActive"`
}

func init() {
	common.CentralHandlerRegistry = append(common.CentralHandlerRegistry, NewCurrencyHandler)
}

func NewCurrencyHandler(addHandler func(string, string, fiber.Handler)) {
	pathIdent := CurrencyIdentifier
	addHandler(http.MethodPost, fmt.Sprintf("%s/create", pathIdent), Create)
	addHandler(http.MethodPost, fmt.Sprintf("%s/read", pathIdent), Read)
	addHandler(http.MethodPost, fmt.Sprintf("%s/update", pathIdent), Update)
	addHandler(http.MethodPost, fmt.Sprintf("%s/delete", pathIdent), Delete)
	addHandler(http.MethodGet, fmt.Sprintf("%s/list", pathIdent), List)
	addHandler(http.MethodPost, fmt.Sprintf("%s/list/:listID", pathIdent), List)
}

func Create(c *fiber.Ctx) error {

	log := zlog.Logger.With().Logger()

	ud, err := commonhelpers.FindUserDetailsFromCtx(c)
	if err != nil {
		log.Error().Err(err).Msg("error while finding user details from ctx")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	log.Debug().Any("ctxUser", ud).Msg("user details from ctx")

	hash := c.Query("hash", "")
	log.Debug().Str("hash", hash).Msg("the hash obtained from request")

	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		log.Error().Err(err).Msg("error while creating ctx with user details")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	var details CurrencyModel
	err = c.BodyParser(&details)
	if err != nil {
		log.Error().Err(err).Msg("error binding request body")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	val := validator.GetValidator()
	err = val.Struct(&details)
	if err != nil {
		log.Error().Err(err).Msg("error while validating request model")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		log.Debug().Msg("doctype and hash is not null")
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			log.Error().Err(err).Msg("error while decrypting table name")
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
			log.Error().Err(err).Msg("error while finding intial status")
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		details.Docstatus = status
	}
	if err := client.Currency.Create().
		SetCode(details.Code).
		SetEnName(details.EnName).
		SetNillableArName(&details.ArName).
		SetNillableSymbol(&details.Symbol).
		SetNillablePrecision(&details.Precision).
		SetCountryID(int32(details.CountryID)).
		SetNillableDoctype(&details.DocType).
		SetNillableDocstatus(&details.Docstatus).
		Exec(ctx); err != nil {
		log.Error().Err(err).Msg("error while inserting data to db")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}

func Update(c *fiber.Ctx) error {

	log := zlog.Logger.With().Logger()

	ud, err := commonhelpers.FindUserDetailsFromCtx(c)
	if err != nil {
		log.Error().Err(err).Msg("error while finding user details from ctx")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	log.Debug().Any("ctxUser", ud).Msg("user details from ctx")

	hash := c.Query("hash", "")
	log.Debug().Str("hash", hash).Msg("the hash obtained from request")

	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		log.Error().Err(err).Msg("error creating context with user details")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	sid := c.Query("id", "")
	log.Debug().Str("id", sid).Msg("id provided in request")

	id, err := strconv.Atoi(sid)
	if err != nil {
		log.Error().Err(err).Msg("error converting id")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	var details CurrencyModel
	err = c.BodyParser(&details)
	if err != nil {
		log.Error().Err(err).Msg("error binding request body")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	val := validator.GetValidator()
	err = val.Struct(&details)
	if err != nil {
		log.Error().Err(err).Msg("error while validating request model")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		log.Debug().Msg("doctype and hash is not null")
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			log.Error().Err(err).Msg("error while decrypting table name")
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
			log.Error().Err(err).Msg("error while finding intial status")
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		details.Docstatus = status
	}
	if err := client.Currency.UpdateOneID(int32(id)).
		SetCode(details.Code).
		SetEnName(details.EnName).
		SetNillableArName(&details.ArName).
		SetNillableSymbol(&details.Symbol).
		SetNillablePrecision(&details.Precision).
		SetCountryID(int32(details.CountryID)).
		SetNillableDoctype(&details.DocType).
		SetNillableDocstatus(&details.Docstatus).
		SetIsActive(details.IsActive).
		Exec(ctx); err != nil {
		log.Error().Err(err).Msg("error while updating data to db")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
func Read(c *fiber.Ctx) error {

	log := zlog.Logger.With().Logger()

	ud, err := commonhelpers.FindUserDetailsFromCtx(c)
	if err != nil {
		log.Error().Err(err).Msg("error while finding user details from ctx")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	log.Debug().Any("ctxUser", ud).Msg("user details from ctx")

	identifier := CurrencyIdentifier

	sid := c.Query("id", "")
	log.Debug().Str("id", sid).Msg("id provided in request")

	id, err := strconv.Atoi(sid)
	if err != nil {
		log.Error().Err(err).Msg("error converting id")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	data, err := client.Currency.Query().WithCountry(func(cq *sdk.CountryQuery) {
		cq.Select(country.FieldID, country.FieldCountryCode, country.FieldEnName)
	}).
		Where(currency.ID(int32(id))).Only(c.Context())

	if err != nil {
		log.Error().Err(err).Msg("error while fetching data")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	encryptedTableName, err := global.EncryptTableName("currency")
	if err != nil {
		log.Error().Err(err).Msg("error encrypting table name")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}
	//find Auditlogs from db
	auditlogs, err := audit.GetLogs(identifier, int(data.ID))
	if err != nil {
		log.Error().Err(err).Msg("error fetching audit logs")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
		Hash:    encryptedTableName,
		Results: common.ResultModel{
			Data:  []any{data},
			Limit: 0,
			Count: 100,
			Audit: common.Audit{
				Log:      auditlogs,
				Comments: "include comment objects here",
			},
		},
	})
}

func List(c *fiber.Ctx) error {

	log := zlog.Logger.With().Logger()

	ud, err := commonhelpers.FindUserDetailsFromCtx(c)
	if err != nil {
		log.Error().Err(err).Msg("error while finding user details from ctx")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	log.Debug().Any("ctxUser", ud).Msg("user details from ctx")

	listID := c.Params("listID", "")

	log.Debug().Str("listID", listID).Msg("listId as per request")

	switch listID {
	case "":
		return listAllData(c)
	default:
		log.Error().Msg("invalid list id. list not implemented")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingIdentifier),
		})
	}
}

func Delete(c *fiber.Ctx) error {

	log := zlog.Logger.With().Logger()

	ud, err := commonhelpers.FindUserDetailsFromCtx(c)
	if err != nil {
		log.Error().Err(err).Msg("error while finding user details from ctx")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	log.Debug().Any("ctxUser", ud).Msg("user details from ctx")

	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		log.Error().Err(err).Msg("error while creating ctx with user details")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	sid := c.Query("id", "")
	log.Debug().Str("id", sid).Msg("id provided in request")

	id, err := strconv.Atoi(sid)
	if err != nil {
		log.Error().Err(err).Msg("error converting id")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	if err := client.Currency.UpdateOneID(int32(id)).
		SetIsActive(false).
		Exec(ctx); err != nil {
		log.Error().Err(err).Msg("error while deleting data from db")
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
