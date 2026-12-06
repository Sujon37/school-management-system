
package section

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Sujon37/school-management-system/internal/response"
)

type SectionHandler struct {
	service *SectionService
}

func NewSectionHandler(service *SectionService) *SectionHandler {
	return &SectionHandler{
		service: service,
	}
}

func (h *SectionHandler) CreateSectionHandler(w http.ResponseWriter, r *http.Request) {

	var input CreateSectionInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	section, err := h.service.CreateSection(r.Context(), input)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusCreated, section)
}

func (h *SectionHandler) GetSectionByIDHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	section, err := h.service.GetSectionByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Section not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve section")
		return
	}

	response.WriteJSON(w, http.StatusOK, section)
}

func (h *SectionHandler) GetAllSectionsHandler(w http.ResponseWriter, r *http.Request) {

	sections, err := h.service.GetAllSections(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to retrieve sections")
		return
	}

	response.WriteJSON(w, http.StatusOK, sections)
}

func (h *SectionHandler) UpdateSectionHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	var input UpdateSectionInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	section, err := h.service.UpdateSection(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Section not found")
			return
		}

		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.WriteJSON(w, http.StatusOK, section)
}

func (h *SectionHandler) DeleteSectionHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	err := h.service.DeleteSection(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteError(w, http.StatusNotFound, "Section not found")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to delete section")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Section deleted successfully",
	})
}
