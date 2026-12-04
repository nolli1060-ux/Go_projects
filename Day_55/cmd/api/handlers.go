package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"addis-eats-api/internal/delivery"
	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	Phone   string   `json:"phone"`
	DishIDs []string `json:"dish_ids"`
}

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]string{
			"status": "ok",
		},
	})
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := app.dishes.All()
	if err != nil {
		app.serverError(w, err)
		return
	}

	if dishes == nil {
		dishes = []menu.Dish{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": dishes,
	})
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)
	if err != nil {
		if errors.Is(err, menu.ErrNotFound) {
			notFound(w, "dish not found")
			return
		}
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": dish,
	})
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createOrderRequest
	if err := dec.Decode(&req); err != nil {
		badRequest(w, "invalid JSON request body")
		return
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		badRequest(w, "request body must contain a single JSON object")
		return
	}

	if len(req.DishIDs) == 0 {
		badRequest(w, "dish_ids must not be empty")
		return
	}

	if strings.TrimSpace(req.Phone) == "" {
		badRequest(w, "phone is required")
		return
	}

	items := make([]menu.Dish, 0, len(req.DishIDs))
	for _, id := range req.DishIDs {
		dish, err := app.dishes.ByID(id)
		if err != nil {
			if errors.Is(err, menu.ErrNotFound) {
				badRequest(w, fmt.Sprintf("unknown dish id: %s", id))
				return
			}
			app.serverError(w, err)
			return
		}
		items = append(items, dish)
	}

	o := order.New(req.Area, req.Phone, items)
	if _, err := o.TotalSantim(); err != nil {
		if errors.Is(err, order.ErrEmptyOrder) || errors.Is(err, delivery.ErrUnservedArea) {
			badRequest(w, err.Error())
			return
		}
		app.serverError(w, err)
		return
	}

	saved, err := app.orders.Save(o)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/orders/%s", saved.ID))
	writeJSON(w, http.StatusCreated, map[string]any{
		"data": saved,
	})
}
