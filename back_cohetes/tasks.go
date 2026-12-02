package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type Rocket struct {
	Satelite int `json:"satelite"`
	Id       int `json:"id"`
}

type HyperRocket struct {
	Id    int     `json:"id"`
	Fuel  float64 `json:"fuel"`
	Parts string  `json:"parts"`
	State string  `json:"state"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Z     float64 `json:"z"`
	Date  string  `json:"date"`
}

func insert_rocket(rocket *Rocket, connection *pgx.Conn, sugar *zap.SugaredLogger) (int, error) {
	sugar_w := sugar.With("operation", "insert_rocket")
	query := "INSERT INTO rockets (satelite) VALUES ($1) RETURNING id"
	var id_d int
	err := connection.QueryRow(context.Background(), query, rocket.Satelite).Scan(&id_d)
	if err != nil {
		sugar_w.Errorw("Failed to insert rocket", "error", err)
		return 0, err
	}
	sugar.Debugw("Rocket inserted successfully")
	return id_d, nil
}

func delete_rocket(id string, connection *pgx.Conn, sugar *zap.SugaredLogger) error {
	query := "DELETE FROM rockets WHERE id = $1"
	sugar_w := sugar.With("operation", "delete_rocket", "rocket_id", id)

	_, err := connection.Exec(context.Background(), query, id)
	if err != nil {
		sugar_w.Errorw("Failed to delete rocket", "error", err)
		return err
	}
	sugar.Debugw("Rocket deleted successfully")
	return nil
}

func update_rocket(rocket *Rocket, connection *pgx.Conn, sugar *zap.SugaredLogger) error {
	query := "UPDATE rockets SET satelite =  $1 WHERE id = $2"
	sugar_w := sugar.With("operation", "update_rocket", "rocket_id", rocket.Id)
	r, err := connection.Exec(context.Background(), query, rocket.Satelite, rocket.Id)
	if err != nil {
		sugar_w.Errorw("Failed to update rocket", "error", err)
		return err
	}
	if r.RowsAffected() == 0 {
		sugar_w.Errorw("Failed to update rocket", "error", "The rocket whith provided id does not exist")
		return errors.New("The rocket whith provided id does not exist")
	}
	sugar.Debugw("Rocket updated successfully")
	return nil

}

func get_rockets(connection *pgx.Conn, sugar *zap.SugaredLogger) ([]Rocket, error) {
	query := "SELECT * FROM rockets LIMIT 100"
	sugar_w := sugar.With("operation", "get_rockets")
	rows, err := connection.Query(context.Background(), query)
	if err != nil {
		sugar_w.Errorw("Failed to get rockets", "error", err)
		return nil, err
	}
	defer rows.Close()

	var rockets []Rocket
	for rows.Next() {
		var rocket Rocket

		err1 := rows.Scan(
			&rocket.Id,
			&rocket.Satelite,
		)

		if err1 != nil {
			return nil, err1
		}

		rockets = append(rockets, rocket)
	}
	sugar.Debugw("Rockets returned successfully")

	return rockets, nil
}

func insert_hyperrocket(h_rocket *HyperRocket, connection *pgx.Conn, sugar *zap.SugaredLogger) error {
	query := "INSERT INTO hyper_rocket (id, fuel, state, parts, x, y, z, date) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
	sugar_w := sugar.With("operation", "insert_hyperrocket", "hyperrocket_id", h_rocket.Id)
	parts_state := json.RawMessage(h_rocket.Parts)
	_, err := connection.Exec(context.Background(), query, h_rocket.Id, h_rocket.Fuel,
		h_rocket.State, parts_state, h_rocket.X, h_rocket.Y, h_rocket.Z, h_rocket.Date)

	if err != nil {
		sugar_w.Errorw("Failed to insert hyper_rocket", "error", err)
	}
	sugar.Debugw("hyperrocket inserted successfully")
	return err
}

func delete_hyperrocketLatest(id string, connection *pgx.Conn, sugar *zap.SugaredLogger) error {
	query := "DELETE FROM hyper_rocket WHERE id = $1 AND date= (SELECT MAX (date) FROM hyper_rocket WHERE id=$1)"
	sugar_w := sugar.With("operation", "insert_hyperrocket", "hyperrocket_id", id)

	_, err := connection.Exec(context.Background(), query, id)
	if err != nil {
		sugar_w.Errorw("Failed to delete hyperrocket", "error", err)
	}
	sugar.Debugw("hyperrocket deleted successfully")
	return err
}

func rocket_info(id string, connection *pgx.Conn, sugar *zap.SugaredLogger) (*Rocket, []HyperRocket, error) {
	query := "SELECT * FROM hyper_rocket WHERE id=$1 ORDER BY date desc"
	sugar_w := sugar.With("operation", "rocket_info", "rocket_id", id)
	var h_rockets []HyperRocket

	rows, err := connection.Query(context.Background(), query, id)
	if err != nil {
		sugar_w.Errorw("Failed to get rocket hyperrockets info", "rocket_id", id)
		return nil, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var h_rocket HyperRocket
		var date_p time.Time

		err1 := rows.Scan(&h_rocket.Id, &h_rocket.Fuel, &h_rocket.Parts, &h_rocket.State, &h_rocket.X, &h_rocket.Y,
			&h_rocket.Z, &date_p,
		)
		h_rocket.Date = date_p.Format("2006-01-02 15:04:05")

		if err1 != nil {
			sugar_w.Errorw("Row Scan failed (hyperrocket)", "rocket_id", id)
			return nil, nil, err1
		}

		h_rockets = append(h_rockets, h_rocket)
	}

	var rocket Rocket

	query2 := "SELECT * FROM rockets WHERE id=$1 LIMIT 1"
	log.Printf(
		"QUERY  conn=%p query=%s",
		conn,
		query2,
	)
	rows2, err2 := connection.Query(context.Background(), query2, id)
	if err2 != nil {
		sugar_w.Errorw("Failed to get rocket info", "rocket_id", id)
		return nil, nil, err2
	}
	defer rows2.Close()
	id_exists := false
	for rows2.Next() {

		err3 := rows2.Scan(&rocket.Id, &rocket.Satelite)

		if err3 != nil {
			sugar_w.Errorw("Row Scan failed (rocket)", "rocket_id", id)
			return nil, nil, err3
		}
		id_exists = true
	}
	if id_exists == false {
		return nil, nil, errors.New("Rocket whit provided id does not exist")
	}
	sugar.Debugw("rocket info returned successfully")

	return &rocket, h_rockets, nil

}
