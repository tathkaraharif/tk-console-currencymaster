package currency

import (
	"encoding/json"
	"errors"
	"fmt"

	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	core "gitlab.com/tathkarah/tk-console-core"
	"gitlab.com/tathkarah/tk-console-core/handler/config"
	"gitlab.com/tathkarah/tk-console-core/handler/interfaces"
	"gitlab.com/tathkarah/tk-console-core/handler/models"
	"gitlab.com/tathkarah/tk-console-core/store"
)

type currencyHandler struct{}

func init() {
	config.CentralHandlerRegistry["currency"] = NewCurrencyHandler
}

func NewCurrencyHandler() interfaces.ModuleHandler {

	c := new(currencyHandler)

	return c
}

func (cu *currencyHandler) Create(c *fiber.Ctx) error {

	userDetails, ok := c.Locals("userDetails").([]byte)
	if !ok {
		return errors.New("role array missing in context")
	}

	var r map[string]any
	err := json.Unmarshal(userDetails, &r)
	if err != nil {
		return errors.New("error in unmarshalling user details")
	}

	username, ok := r["user_details"].(map[string]any)["fullName"].(string)
	if !ok {
		return errors.New("error in getting name from details")
	}

	roles, ok := r["roles"].([]interface{})
	if !ok {
		return errors.New("error in getting roles from details")
	}

	var details models.Currency

	c.BodyParser(&details)

	gen, err := core.Store.GetID(c.Context(), "Currencies")
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	id := strconv.Itoa(gen)
	if id == "" {
		return c.Status(500).SendString("error in generation of documentId")
	}
	details.DocumentInfo.Type = "DocumentInfo"
	details.DocumentInfo.DocumentType = "PUBLISHABLE"
	details.DocumentInfo.Is_active = true
	details.DocumentInfo.Created_by = username
	details.DocumentInfo.Created_at = time.Now()
	details.DocumentInfo.Modified_by = details.DocumentInfo.Created_by
	details.DocumentInfo.Modified_at = details.DocumentInfo.Created_at
	details.DocumentInfo.DocumentID = id
	if err := details.DocumentInfo.ExecuteWorkflow("create", roles); err != nil {
		fmt.Println("error is:", err.Error())
		return c.Status(500).SendString(err.Error())
	}

	err = config.Validate.Struct(details)
	if err != nil {
		return c.Status(400).SendString(err.Error())
	}

	record := &store.Record{
		Value: details,
	}

	if err := core.Store.Write(c.Context(), record, store.WriteTo("", "Currencies")); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	return c.Status(201).SendString("created currency")
}

func (cu *currencyHandler) Read(c *fiber.Ctx) error {

	key := c.Query("id")

	data := []any{}
	if err := core.Store.Read(c.Context(), key, &data, store.ReadFrom("", "Currencies")); err != nil {
		return err
	}

	return c.Status(200).JSON(data)
}

func (cu *currencyHandler) Update(c *fiber.Ctx) error {

	userDetails, ok := c.Locals("userDetails").([]byte)
	if !ok {
		return errors.New("role array missing in context")
	}

	var r map[string]any
	err := json.Unmarshal(userDetails, &r)
	if err != nil {
		return errors.New("error in unmarshalling user details")
	}

	username, ok := r["user_details"].(map[string]any)["fullName"].(string)
	if !ok {
		return errors.New("error in getting name from details")
	}

	roles, ok := r["roles"].([]interface{})
	if !ok {
		return errors.New("error in getting roles from details")
	}

	key := c.Query("id")

	dataType := c.Query("type", "currency")

	if dataType == "currencyConversion" {

		var details models.CurrencyConversion
		c.BodyParser(&details)
		details.DocumentInfo.Type = "DocumentInfo"
		details.DocumentInfo.DocumentType = "PUBLISHABLE"
		details.DocumentInfo.Modified_by = username
		details.DocumentInfo.Modified_at = time.Now()
		if err := details.DocumentInfo.ExecuteWorkflow("create", roles); err != nil {
			fmt.Println("error is:", err.Error())
			return c.Status(500).SendString(err.Error())
		}

		record := &store.Record{
			Key:   key,
			Value: details,
		}

		if err := core.Store.Write(c.Context(), record, store.WriteTo("", "CurrencyConversions")); err != nil {
			c.Status(500).SendString(err.Error())
			return err
		}

		return c.Status(200).SendString("update success")
	}

	var details models.Currency
	c.BodyParser(&details)
	details.DocumentInfo.Modified_by = username
	details.DocumentInfo.Modified_at = time.Now()

	record := &store.Record{
		Key:   key,
		Value: details,
	}

	if err := core.Store.Write(c.Context(), record, store.WriteTo("", "Currencies")); err != nil {
		c.Status(500).SendString(err.Error())
		return err
	}

	return c.Status(200).SendString("update success")
}

func (cu *currencyHandler) Delete(c *fiber.Ctx) error {

	userDetails, ok := c.Locals("userDetails").([]byte)
	if !ok {
		return errors.New("role array missing in context")
	}

	var r map[string]any
	err := json.Unmarshal(userDetails, &r)
	if err != nil {
		return errors.New("error in unmarshalling user details")
	}

	username, ok := r["user_details"].(map[string]any)["fullName"].(string)
	if !ok {
		return errors.New("error in getting name from details")
	}

	roles, ok := r["roles"].([]interface{})
	if !ok {
		return errors.New("error in getting roles from details")
	}

	key := c.Query("id")

	dataType := c.Query("type", "currency")

	if dataType == "currencyConversion" {

		var details models.CurrencyConversion
		c.BodyParser(&details)
		details.DocumentInfo.Type = "DocumentInfo"
		details.DocumentInfo.DocumentType = "PUBLISHABLE"
		details.DocumentInfo.Is_active = false
		details.DocumentInfo.Modified_by = username
		details.DocumentInfo.Modified_at = time.Now()
		if err := details.DocumentInfo.ExecuteWorkflow("create", roles); err != nil {
			fmt.Println("error is:", err.Error())
			return c.Status(500).SendString(err.Error())
		}

		record := &store.Record{
			Key:   key,
			Value: details,
		}

		if err := core.Store.Write(c.Context(), record, store.WriteTo("", "CurrencyConversions")); err != nil {
			c.Status(500).SendString(err.Error())
			return err
		}

		return c.Status(200).SendString("update success")
	}

	var details models.Currency
	c.BodyParser(&details)
	details.DocumentInfo.Is_active = false
	details.DocumentInfo.Modified_by = username
	details.DocumentInfo.Modified_at = time.Now()

	record := &store.Record{
		Key:   key,
		Value: details,
	}

	if err := core.Store.Write(c.Context(), record, store.WriteTo("", "Currencies")); err != nil {
		c.Status(500).SendString(err.Error())
		return err
	}

	return c.Status(200).SendString("update success")
}

func (cu *currencyHandler) List(c *fiber.Ctx) error {

	var qrys string
	var details models.Region
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil {
		return c.Status(500).SendString(err.Error())

	}
	c.BodyParser(&details)
	qrys = "has(enName)"
	if limit > 0 {
		qrys = fmt.Sprintf("%s,first: %d", qrys, limit)

	}
	if offset > 0 {
		qrys = fmt.Sprintf("%s,offset: %d", qrys, offset)

	}
	qrys = fmt.Sprintf("%s) @filter(type(Currencies)", qrys)
	if details != (models.Region{}) {
		if details.EnName != "" {
			qrys = fmt.Sprintf("%s and regexp(enName, /.*%s.*/)", qrys, details.EnName)

		}
	}

	qry := fmt.Sprintf(`{
		totalRecords as var(func: has(enName)) @filter(type(Currencies)) {
			uid
		  }

		  countRecords(func: uid(totalRecords)) {
			total: count(uid)
		  }
	records(func: %s) {
		uid
		code
		enName
		arName
		symbol
		precision
		country {
		  uid
		  enName
		arName
		}
		conversions {
			toCurrency{
				uid 
				enName
		        arName
			}
			company
			multiplyRate
			divideRate
			bufferRate
			validFrom
			validTo
		}
	  documentInfo{
  		createdBy
		createdAt
		modifiedBy
		modifiedAt
		isActive
		documentStatus
		documentType
	  }
	}
  }`, qrys)
	var data []any
	if err := core.Store.Query(c.Context(), qry, &data); err != nil {
		return c.Status(500).SendString(err.Error())

	}

	return c.Status(200).JSON(data)
}
