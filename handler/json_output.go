package handler

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

type jsonPvAndUv struct {
	AnalysisType string `json:"analysis_type"`
	Pv           int32  `json:"pv"`
	Uv           int32  `json:"uv"`
}

type jsonKeyHits struct {
	Value string `json:"value"`
	Hits  int    `json:"hits"`
}

type jsonMostVisitedFields struct {
	AnalysisType string        `json:"analysis_type"`
	Items        []jsonKeyHits `json:"items"`
}

type jsonStatusUri struct {
	Value string `json:"value"`
	Hits  int    `json:"hits"`
}

type jsonStatus struct {
	Status int             `json:"status"`
	Hits   int             `json:"hits"`
	Uris   []jsonStatusUri `json:"uris"`
}

type jsonMostFrequentStatus struct {
	AnalysisType string       `json:"analysis_type"`
	Items        []jsonStatus `json:"items"`
}

type jsonAverageTimeUri struct {
	URI    string  `json:"uri"`
	Average float64 `json:"average_response_time"`
}

type jsonLargestAverageTimeUris struct {
	AnalysisType string               `json:"analysis_type"`
	Items        []jsonAverageTimeUri `json:"items"`
}

type jsonPercentTimeUri struct {
	URI        string  `json:"uri"`
	Percentile float64 `json:"percentile"`
	Time       float64 `json:"response_time"`
}

type jsonLargestPercentTimeUris struct {
	AnalysisType string               `json:"analysis_type"`
	Items        []jsonPercentTimeUri `json:"items"`
}

type jsonLocationIp struct {
	IP   string `json:"ip"`
	Hits int    `json:"hits"`
}

type jsonLocationCity struct {
	City string           `json:"city"`
	Hits int              `json:"hits"`
	IPs  []jsonLocationIp `json:"ips"`
}

type jsonLocationCountry struct {
	Country string               `json:"country"`
	Hits    int                  `json:"hits"`
	Cities  []jsonLocationCity   `json:"cities"`
}

type jsonMostVisitedLocations struct {
	AnalysisType string                `json:"analysis_type"`
	Items        []jsonLocationCountry  `json:"items"`
}

func printJSON(value interface{}) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal json output error: %v\n", err)
		return
	}
	fmt.Println(string(data))
}

func limitJSONKeys(limit int, keys []string) []string {
	if limit <= 0 {
		return keys[:0]
	}
	if limit < len(keys) {
		return keys[:limit]
	}
	return keys
}

func (handler *PvAndUvHandler) OutputJSON(limit int) {
	printJSON(jsonPvAndUv{
		AnalysisType: "pv_and_uv",
		Pv:           handler.pv,
		Uv:           handler.uv,
	})
}

func (handler *MostVisitedFieldsHandler) OutputJSON(limit int) {
	keys := make([]string, 0, len(handler.countMap))
	for k := range handler.countMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if handler.countMap[keys[i]] == handler.countMap[keys[j]] {
			return keys[i] < keys[j]
		}
		return handler.countMap[keys[i]] > handler.countMap[keys[j]]
	})
	keys = limitJSONKeys(limit, keys)
	items := make([]jsonKeyHits, 0, len(keys))
	for _, k := range keys {
		items = append(items, jsonKeyHits{Value: k, Hits: handler.countMap[k]})
	}
	analysisType := "most_visited_fields"
	switch handler.analysisType {
	case AnalysisTypeVisitedIps:
		analysisType = "most_visited_ips"
	case AnalysisTypeVisitedUris:
		analysisType = "most_visited_uris"
	case AnalysisTypeVisitedUserAgents:
		analysisType = "most_visited_user_agents"
	}
	printJSON(jsonMostVisitedFields{AnalysisType: analysisType, Items: items})
}

func (handler *MostVisitedLocationsHandler) OutputJSON(limit int) {
	countryKeys := make([]string, 0, len(handler.countryCountMap))
	for k := range handler.countryCountMap {
		countryKeys = append(countryKeys, k)
	}
	sort.Slice(countryKeys, func(i, j int) bool {
		if handler.countryCountMap[countryKeys[i]] == handler.countryCountMap[countryKeys[j]] {
			return countryKeys[i] < countryKeys[j]
		}
		return handler.countryCountMap[countryKeys[i]] > handler.countryCountMap[countryKeys[j]]
	})
	countryKeys = limitJSONKeys(limit, countryKeys)

	items := make([]jsonLocationCountry, 0, len(countryKeys))
	for _, country := range countryKeys {
		cityKeys := make([]string, 0, len(handler.countryCityCountMap[country]))
		for k := range handler.countryCityCountMap[country] {
			cityKeys = append(cityKeys, k)
		}
		sort.Slice(cityKeys, func(i, j int) bool {
			if handler.countryCityCountMap[country][cityKeys[i]] == handler.countryCityCountMap[country][cityKeys[j]] {
				return cityKeys[i] < cityKeys[j]
			}
			return handler.countryCityCountMap[country][cityKeys[i]] > handler.countryCityCountMap[country][cityKeys[j]]
		})
		cityKeys = limitJSONKeys(limit, cityKeys)

		cities := make([]jsonLocationCity, 0, len(cityKeys))
		for _, city := range cityKeys {
			ipKeys := make([]string, 0, len(handler.countryCityIpCountMap[country][city]))
			for k := range handler.countryCityIpCountMap[country][city] {
				ipKeys = append(ipKeys, k)
			}
			sort.Slice(ipKeys, func(i, j int) bool {
				if handler.countryCityIpCountMap[country][city][ipKeys[i]] == handler.countryCityIpCountMap[country][city][ipKeys[j]] {
					return ipKeys[i] < ipKeys[j]
				}
				return handler.countryCityIpCountMap[country][city][ipKeys[i]] > handler.countryCityIpCountMap[country][city][ipKeys[j]]
			})
			ipKeys = limitJSONKeys(limit, ipKeys)

			ips := make([]jsonLocationIp, 0, len(ipKeys))
			for _, ip := range ipKeys {
				ips = append(ips, jsonLocationIp{IP: ip, Hits: handler.countryCityIpCountMap[country][city][ip]})
			}
			cities = append(cities, jsonLocationCity{
				City: city,
				Hits: handler.countryCityCountMap[country][city],
				IPs:  ips,
			})
		}
		items = append(items, jsonLocationCountry{
			Country: country,
			Hits:    handler.countryCountMap[country],
			Cities:  cities,
		})
	}
	printJSON(jsonMostVisitedLocations{AnalysisType: "most_visited_locations", Items: items})
}

func (handler *MostFrequentStatusHandler) OutputJSON(limit int) {
	statusKeys := make([]int, 0, len(handler.statusCountMap))
	for k := range handler.statusCountMap {
		statusKeys = append(statusKeys, k)
	}
	sort.Ints(statusKeys)

	items := make([]jsonStatus, 0, len(statusKeys))
	for _, status := range statusKeys {
		uriKeys := make([]string, 0, len(handler.statusUriCountMap[status]))
		for k := range handler.statusUriCountMap[status] {
			uriKeys = append(uriKeys, k)
		}
		sort.Slice(uriKeys, func(i, j int) bool {
			if handler.statusUriCountMap[status][uriKeys[i]] == handler.statusUriCountMap[status][uriKeys[j]] {
				return uriKeys[i] < uriKeys[j]
			}
			return handler.statusUriCountMap[status][uriKeys[i]] > handler.statusUriCountMap[status][uriKeys[j]]
		})
		uriKeys = limitJSONKeys(limit, uriKeys)

		uris := make([]jsonStatusUri, 0, len(uriKeys))
		for _, uri := range uriKeys {
			uris = append(uris, jsonStatusUri{Value: uri, Hits: handler.statusUriCountMap[status][uri]})
		}
		items = append(items, jsonStatus{
			Status: status,
			Hits:   handler.statusCountMap[status],
			Uris:   uris,
		})
	}
	printJSON(jsonMostFrequentStatus{AnalysisType: "most_frequent_status", Items: items})
}

func (handler *LargestAverageTimeUrisHandler) OutputJSON(limit int) {
	timeCostMap := make(map[string]float64)
	for uri, costList := range handler.timeCostListMap {
		var sum float64
		for _, cost := range costList {
			sum += cost
		}
		timeCostMap[uri] = sum / float64(len(costList))
	}
	keys := make([]string, 0, len(timeCostMap))
	for k := range timeCostMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if timeCostMap[keys[i]] == timeCostMap[keys[j]] {
			return keys[i] < keys[j]
		}
		return timeCostMap[keys[i]] > timeCostMap[keys[j]]
	})
	keys = limitJSONKeys(limit, keys)
	items := make([]jsonAverageTimeUri, 0, len(keys))
	for _, k := range keys {
		items = append(items, jsonAverageTimeUri{URI: k, Average: timeCostMap[k]})
	}
	printJSON(jsonLargestAverageTimeUris{AnalysisType: "largest_average_time_uris", Items: items})
}

func (handler *LargestPercentTimeUrisHandler) OutputJSON(limit int) {
	timeCostMap := make(map[string]float64)
	for uri, costList := range handler.timeCostListMap {
		sort.Float64s(costList)
		index := int(math.Ceil(handler.percentile/100*float64(len(costList))) - 1)
		timeCostMap[uri] = costList[index]
	}
	keys := make([]string, 0, len(timeCostMap))
	for k := range timeCostMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if timeCostMap[keys[i]] == timeCostMap[keys[j]] {
			return keys[i] < keys[j]
		}
		return timeCostMap[keys[i]] > timeCostMap[keys[j]]
	})
	keys = limitJSONKeys(limit, keys)
	items := make([]jsonPercentTimeUri, 0, len(keys))
	for _, k := range keys {
		items = append(items, jsonPercentTimeUri{URI: k, Percentile: handler.percentile, Time: timeCostMap[k]})
	}
	printJSON(jsonLargestPercentTimeUris{AnalysisType: "largest_percent_time_uris", Items: items})
}
