package model

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type GeoInfo struct {
	FormatAddress string `json:"formatAddress"`
	Province      string `json:"province"`
	ProvinceCode  string `json:"provinceCode"`
	City          string `json:"city"`
	CityCode      string `json:"cityCode"`
	District      string `json:"district"`
	DistrictCode  string `json:"districtCode"`
	Street        string `json:"street"`
	StreetCode    string `json:"streetCode"`
	Adcode        string `json:"adcode"`
	Level         string `json:"level"`
}

func (g *GeoInfo) SetRegion(level, name, code string) {
	switch level {
	case "province":
		g.Province = name
		g.ProvinceCode = code
	case "city":
		g.City = name
		g.CityCode = code
	case "district":
		g.District = name
		g.DistrictCode = code
	}
}

func (g *GeoInfo) NormalizeFormatAddress() {
	g.FormatAddress = g.Province + g.City + g.District + g.Street
}
