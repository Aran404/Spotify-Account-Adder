package ocr

import (
	logger "Telegram/Core/Log"
	methods "Telegram/Core/Methods"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
)

var (
	ContentType string
)

func (in *Instance) BuildPayload() *bytes.Buffer {
	form := new(bytes.Buffer)
	writer := multipart.NewWriter(form)

	encoded := in.Encoded // utils.ImageToB64(in.Path)

	SetField := func(k, v string) {
		err := writer.WriteField(k, v)

		if err != nil {
			logger.LogError(logger.GetStackTrace(), err.Error())
			return
		}

	}

	for k, v := range map[string]string{
		"base64Image":       encoded,
		"language":          "tur",
		"detectOrientation": "true",
		"scale":             "true",
		"isOverlayRequired": "true",
		"OCREngine":         "3",
	} {
		SetField(k, v)
	}

	ContentType = writer.FormDataContentType()

	return form
}

func (in *Instance) ConvertImageToAscii() *Response {
	req, err := http.NewRequest("POST", "https://api.ocr.space/parse/image", in.BuildPayload())

	if err != nil {
		logger.LogError(logger.GetStackTrace(), err.Error())
		return nil
	}

	req.Header.Set("apikey", in.ApiKey)
	req.Header.Set("Content-Type", ContentType)

	resp, err := in.Client.Do(req)

	if err != nil {
		logger.LogError(logger.GetStackTrace(), err.Error())
		return nil
	}

	var Object *Response

	if err := json.NewDecoder(resp.Body).Decode(&Object); err != nil {
		logger.LogError(logger.GetStackTrace(), err.Error())
		return nil
	}

	for in.Tries < methods.Config.Ocr.RetriesOnGetOcr {
		if Object.IsErroredOnProcessing {
			in.Tries++
			return in.ConvertImageToAscii()
		} else {
			break
		}
	}

	return Object
}
