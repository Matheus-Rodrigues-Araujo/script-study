package db

import (
	"database/sql"
	"equipmentstats/internal/domain"
)

func InsertCPEStats(tx *sql.Tx) ([]domain.InsertedStat, error) {
	return []domain.InsertedStat{
		{ModelName: "Archer G1", ModelID: 101},
		{ModelName: "Archer G2", ModelID: 102},
		{ModelName: "Archer C80", ModelID: 103},
		{ModelName: "Archer AX10", ModelID: 104},
		{ModelName: "Archer AX50", ModelID: 105},
		{ModelName: "Mercusys AC12G", ModelID: 106},
		{ModelName: "DIR-615", ModelID: 107},
		{ModelName: "DIR-825", ModelID: 108},
	}, nil
}

func InsertSTBStats(tx *sql.Tx) ([]domain.InsertedStat, error) {
	return []domain.InsertedStat{
		{ModelName: "Claro Box TV", ModelID: 201},
		{ModelName: "Claro Box TV 4K", ModelID: 202},
		{ModelName: "NET Top Box HD", ModelID: 203},
		{ModelName: "NET Top Box 4K", ModelID: 204},
		{ModelName: "Vivo Play Box", ModelID: 205},
		{ModelName: "Oi TV Box", ModelID: 206},
	}, nil
}

func InsertONUStats(tx *sql.Tx) ([]domain.InsertedStat, error) {
	return []domain.InsertedStat{
		{ModelName: "ZXHN-F660", ModelID: 301},
		{ModelName: "Huawei HG8245H", ModelID: 302},
		{ModelName: "Fiberhome HG6245D", ModelID: 303},
		{ModelName: "Nokia G-240G-E", ModelID: 304},
		{ModelName: "ZTE F601", ModelID: 305},
		{ModelName: "Huawei EG8245H5", ModelID: 306},
		{ModelName: "Fiberhome AN5506-04-F", ModelID: 307},
		{ModelName: "V-Solution V2801RW", ModelID: 308},
	}, nil
}
