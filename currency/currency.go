package currency

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gitlab.com/tathkarah/tk-backend-sdk/audit"
	common "gitlab.com/tathkarah/tk-backend-sdk/common"
	commonhelpers "gitlab.com/tathkarah/tk-backend-sdk/common/helpers"
	"gitlab.com/tathkarah/tk-backend-sdk/common/tkerrors"
	"gitlab.com/tathkarah/tk-backend-sdk/notify"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/client"
	"gitlab.com/tathkarah/tk-backend-sdk/sdk/currency"
	global "gitlab.com/tathkarah/tk-backend-sdk/workflow/wf-functions"
)

const CurrencyIdentifier string = "currency"

type CurrencyModel struct {
	ID        int    `json:"id,omitempty"`
	Code      string `json:"code,omitempty"`
	EnName    string `json:"enName,omitempty"`
	ArName    string `json:"arName,omitempty"`
	Symbol    string `json:"symbol,omitempty"`
	Precision int    `json:"precision,omitempty"`
	CountryID int    `json:"countryId,omitempty"`
	Docstatus string `json:"docstatus,omitempty"`
	DocType   string `json:"doctype,omitempty"`
}
type currencyHandler struct{}

func init() {
	common.CentralHandlerRegistry[CurrencyIdentifier] = NewCurrencyHandler
}

func NewCurrencyHandler() common.ModuleHandler {

	c := new(currencyHandler)

	return c
}

func (h *currencyHandler) Create(c *fiber.Ctx) error {
	hash := c.Query("hash", "")
	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	var details CurrencyModel
	err = c.BodyParser(&details)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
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
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}

func (h *currencyHandler) Update(c *fiber.Ctx) error {
	hash := c.Query("hash", "")
	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	var details CurrencyModel
	err = c.BodyParser(&details)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}

	client := client.GetClient()
	if details.DocType != "" && hash != "" {
		tablename, err := notify.DecryptTableName(hash)
		if err != nil {
			return c.Status(200).JSON(common.NewStandardResponse{
				Success: false,
				Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
			})
		}
		status, err := global.GetStatus(tablename, details.DocType)
		if err != nil {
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
		Exec(ctx); err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
func (h *currencyHandler) Read(c *fiber.Ctx) error {

	identifier := c.Params("identifier", "")
	if identifier == "" {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingIdentifier),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	data, err := client.Currency.Query().
		Where(currency.ID(int32(id))).Only(c.Context())

	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	encryptedTableName, err := global.EncryptTableName("currency")
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorInput + err.Error()),
		})
	}
	//find Auditlogs from db
	auditlogs, err := audit.GetLogs(identifier, int(data.ID))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
		Results: common.ResultModel{
			Data: struct {
				Data any    `json:"data"`
				Hash string `json:"hash"`
			}{
				Data: data,
				Hash: encryptedTableName,
			},
			Limit: 0,
			Count: 100,
			Audit: common.Audit{
				Log:      auditlogs,
				Comments: "include comment objects here",
			},
		},
	})
}

func (h *currencyHandler) List(c *fiber.Ctx) error {

	switch c.Params("listID", "") {
	case "":
		return h.listAllData(c)
	default:
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingIdentifier),
		})
	}
}

func (h *currencyHandler) Delete(c *fiber.Ctx) error {

	ctx, err := commonhelpers.CreateContextWithUsersDetails(c)
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkForbiddenError(tkerrors.ErrorFindingUserDetailsFromCtx + err.Error()),
		})
	}

	id, err := strconv.Atoi(c.Query("id", ""))
	if err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkBadRequestError(tkerrors.ErrorFindingID + err.Error()),
		})
	}

	client := client.GetClient()

	if err := client.Currency.UpdateOneID(int32(id)).
		SetIsActive(false).
		Exec(ctx); err != nil {
		return c.Status(200).JSON(common.NewStandardResponse{
			Success: false,
			Error:   tkerrors.TkInternalError(tkerrors.ErrorPerformingOperation + err.Error()),
		})
	}

	return c.Status(200).JSON(common.NewStandardResponse{
		Success: true,
	})
}
