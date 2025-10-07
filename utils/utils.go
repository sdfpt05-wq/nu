package utils

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/pkg/errors"
)

type cell struct {
	Lac int `json:"lac"`
	Cid int `json:"cid"`
	Dbm int `json:"dbm"`
}

type towers struct {
	Ev    string `json:"ev"`
	Mcc   *int   `json:"mcc"`
	Mnc   *int   `json:"mnc"`
	Cells []cell `json:"tws"`
}

func ReFindInt(s string) (m string, err error) {
	re := regexp.MustCompile(`[-]?\d[\d,]*[\.]?[\d{2}]*`)
	match := re.FindStringSubmatch(s)
	if len(match) >= 1 {
		m = match[0]
	} else {
		err = errors.New("no match found")
	}
	return
}

func ParseCells(cells string) (tws *towers, err error) {
	tws = &towers{}

	//+CPSI: GSM,Online,639-02,0x100d,5202,13 EGSM 900,-48,0,55-51

	adjCellToken := "#MONI: Adj Cell"
	//#MONI: Adj Cell5,[LAC: 6180,Id: 41074],ARFCN: 14,PWR: -92dbm,C1:10-C2:10

	adjCellTmpl := "#MONI: Adj Cell%d,[LAC: %d,Id: %d],ARFCN: %d,PWR: %d"

	//#MONI: SAF-COM,BSIC: 19,RXQual: 255,LAC: 4109,Id: 5202,ARFCN: 13,PWR: -48dBm,C1:55-C2:51
	mainCellTmpl := ",LAC: %d,Id: %d,ARFCN: %d,PWR: %d"

	for _, token := range strings.Split(cells, "\n") {
		// fmt.Println(token)
		if strings.Contains(token, "+CPSI:") {
			subTokens := strings.Split(token, ",")

			if len(subTokens) > 3 && strings.Contains(subTokens[2], "-") {

				info := strings.Split(subTokens[2], "-")
				tws.Mcc = new(int)
				*tws.Mcc, err = strconv.Atoi(info[0])
				if err != nil {
					return
				}
				tws.Mnc = new(int)
				*tws.Mnc, err = strconv.Atoi(info[1])
				if err != nil {
					return
				}
			}

		} else if strings.Contains(token, adjCellToken) {
			i := strings.Index(token, adjCellToken)
			var cellno, lac, cid, arfcn, dbm int
			_, err = fmt.Sscanf(token[i:], adjCellTmpl, &cellno, &lac, &cid, &arfcn, &dbm)
			if err != nil {
				return
			}

			cell := cell{}
			cell.Lac = lac
			cell.Cid = cid
			cell.Dbm = dbm

			tws.Cells = append(tws.Cells, cell)

		} else if strings.Contains(token, ",LAC: ") {
			i := strings.Index(token, ",LAC: ")
			var lac, cid, arfcn, dbm int

			_, err := fmt.Sscanf(token[i:], mainCellTmpl, &lac, &cid, &arfcn, &dbm)
			if err != nil {
				return nil, err
			}

			cell := cell{}
			cell.Lac = lac
			cell.Cid = cid
			cell.Dbm = dbm
			tws.Cells = append(tws.Cells, cell)
		}

		if strings.Contains(token, "+CPSI: WCDMA,") {
			//+CPSI: WCDMA,Online,639-02,0x1196,65581202,WCDMA 900,256,2949,0,3.5,55,26,57,-23
			i := strings.Index(token, "+CPSI: WCDMA,")
			token = token[i:]
			subTokens := strings.Split(token, ",")

			if len(subTokens) >= 14 {
				cell := cell{}
				dbmS, err := ReFindInt(subTokens[13])
				if err != nil {
					return tws, err
				}

				cell.Dbm, err = strconv.Atoi(dbmS)
				if err != nil {
					return tws, err
				}

				lacX := strings.Replace(subTokens[3], "0X", "", -1)
				lacX = strings.Replace(lacX, "0x", "", -1)

				lac, err := strconv.ParseInt(lacX, 16, 64)
				if err != nil {
					return tws, err
				}
				cell.Lac = int(lac)

				cell.Cid, err = strconv.Atoi(subTokens[4])
				if err != nil {
					return tws, err
				}

				tws.Cells = append(tws.Cells, cell)

			}
		}
	}

	return
}

func StringToUint(string2 string) uint {
	u64, err := strconv.ParseUint(string2, 10, 32)
	if err != nil {
		fmt.Println(err)
	}
	return uint(u64)
}

func GetUIDFromRequest(r *http.Request) string {
	vars := mux.Vars(r)
	return vars["uid"]
}

func GetAuthToken(r *http.Request) string {
	return r.Header.Get("Authorization")
}
