package xts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Product types
const (
	ProductMIS  = "MIS"
	ProductNRML = "NRML"
)

// Order types
const (
	OrderTypeMarket     = "MARKET"
	OrderTypeLimit      = "LIMIT"
	OrderTypeStopMarket = "STOPMARKET"
	OrderTypeStopLimit  = "STOPLIMIT"
)

// Transaction types
const (
	TransactionTypeBuy  = "BUY"
	TransactionTypeSell = "SELL"
)

// Squareoff modes
const (
	SquareoffDaywise = "DayWise"
	SquareoffNetwise = "Netwise"
)

// Squareoff quantity types
const (
	SquareoffQuantityExact      = "ExactQty"
	SquareoffQuantityPercentage = "Percentage"
)

// Validity types
const (
	ValidityDay = "DAY"
)

// Exchange segments
const (
	ExchangeNSECM = "NSECM"
	ExchangeNSEFO = "NSEFO"
	ExchangeNSECD = "NSECD"
	ExchangeMCXFO = "MCXFO"
	ExchangeBSECM = "BSECM"
	ExchangeBSEFO = "BSEFO"
)

// XTSConnect represents the main API client
type XTSConnect struct {
	APIKey           string
	SecretKey        string
	Source           string
	RootURL          string
	Token            string
	UserID           string
	IsInvestorClient bool
	Debug            bool
	Timeout          time.Duration
	DisableSSL       bool
	httpClient       *http.Client
}

// Config holds configuration settings
type Config struct {
	RootURL    string
	DisableSSL bool
}

// NewXTSConnect creates a new XTS Connect client
func NewXTSConnect(apiKey, secretKey, source string, config *Config) *XTSConnect {
	rootURL := "https://jtrade.jainam.in:5000"
	disableSSL := false

	if config != nil {
		if config.RootURL != "" {
			rootURL = config.RootURL
		}
		disableSSL = config.DisableSSL
	}

	return &XTSConnect{
		APIKey:     apiKey,
		SecretKey:  secretKey,
		Source:     source,
		RootURL:    rootURL,
		Timeout:    7 * time.Second,
		DisableSSL: disableSSL,
		httpClient: &http.Client{
			Timeout: 7 * time.Second,
		},
	}
}

// Routes for API endpoints
var routes = map[string]string{
	// Interactive API endpoints
	"user.login":                  "/interactive/user/session",
	"user.logout":                 "/interactive/user/session",
	"user.profile":                "/interactive/user/profile",
	"user.balance":                "/interactive/user/balance",
	"orders":                      "/interactive/orders",
	"trades":                      "/interactive/orders/trades",
	"order.status":                "/interactive/orders",
	"order.place":                 "/interactive/orders",
	"bracketorder.place":          "/interactive/orders/bracket",
	"bracketorder.modify":         "/interactive/orders/bracket",
	"bracketorder.cancel":         "/interactive/orders/bracket",
	"order.place.cover":           "/interactive/orders/cover",
	"order.exit.cover":            "/interactive/orders/cover",
	"order.modify":                "/interactive/orders",
	"order.cancel":                "/interactive/orders",
	"order.cancelall":             "/interactive/orders/cancelall",
	"order.history":               "/interactive/orders",
	"portfolio.positions":         "/interactive/portfolio/positions",
	"portfolio.holdings":          "/interactive/portfolio/holdings",
	"portfolio.positions.convert": "/interactive/portfolio/positions/convert",
	"portfolio.squareoff":         "/interactive/portfolio/squareoff",
	"portfolio.dealerpositions":   "/interactive/portfolio/dealerpositions",
	"order.dealer.status":         "/interactive/orders/dealerorderbook",
	"dealer.trades":               "/interactive/orders/dealertradebook",

	// Market API endpoints
	"market.login":                               "/apibinarymarketdata/auth/login",
	"market.logout":                              "/apibinarymarketdata/auth/logout",
	"market.config":                              "/apibinarymarketdata/config/clientConfig",
	"market.instruments.master":                  "/apibinarymarketdata/instruments/master",
	"market.instruments.subscription":            "/apibinarymarketdata/instruments/subscription",
	"market.instruments.unsubscription":          "/apibinarymarketdata/instruments/subscription",
	"market.instruments.ohlc":                    "/apibinarymarketdata/instruments/ohlc",
	"market.instruments.indexlist":               "/apibinarymarketdata/instruments/indexlist",
	"market.instruments.quotes":                  "/apibinarymarketdata/instruments/quotes",
	"market.search.instrumentsbyid":              "/apibinarymarketdata/search/instrumentsbyid",
	"market.search.instrumentsbystring":          "/apibinarymarketdata/search/instruments",
	"market.instruments.instrument.series":       "/apibinarymarketdata/instruments/instrument/series",
	"market.instruments.instrument.equitysymbol": "/apibinarymarketdata/instruments/instrument/symbol",
	"market.instruments.instrument.futuresymbol": "/apibinarymarketdata/instruments/instrument/futureSymbol",
	"market.instruments.instrument.optionsymbol": "/apibinarymarketdata/instruments/instrument/optionsymbol",
	"market.instruments.instrument.optiontype":   "/apibinarymarketdata/instruments/instrument/optionType",
	"market.instruments.instrument.expirydate":   "/apibinarymarketdata/instruments/instrument/expiryDate",
}

// LoginResponse represents the login response
type LoginResponse struct {
	Type        string `json:"type"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Result      struct {
		Token            string `json:"token"`
		UserID           string `json:"userID"`
		IsInvestorClient bool   `json:"isInvestorClient"`
	} `json:"result"`
}

// InteractiveLogin performs login for interactive API.
// Returns raw JSON response, parsed response, and error.
func (c *XTSConnect) InteractiveLogin() (rawJSON []byte, loginResp *LoginResponse, err error) {
	params := map[string]string{
		"appKey":    c.APIKey,
		"secretKey": c.SecretKey,
		"source":    c.Source,
	}

	rawJSON, err = c.post("user.login", params)
	if err != nil {
		return rawJSON, nil, err
	}

	loginResp = &LoginResponse{}
	if err := json.Unmarshal(rawJSON, loginResp); err != nil {
		return rawJSON, nil, err
	}

	if loginResp.Result.Token != "" {
		c.Token = loginResp.Result.Token
		c.UserID = loginResp.Result.UserID
		c.IsInvestorClient = loginResp.Result.IsInvestorClient
	}

	return rawJSON, loginResp, nil
}

// MarketDataLogin performs login for market data API.
// Returns raw JSON response, parsed response, and error.
func (c *XTSConnect) MarketDataLogin() (rawJSON []byte, loginResp *LoginResponse, err error) {
	params := map[string]string{
		"appKey":    c.APIKey,
		"secretKey": c.SecretKey,
		"source":    c.Source,
	}

	rawJSON, err = c.post("market.login", params)
	if err != nil {
		return rawJSON, nil, err
	}

	loginResp = &LoginResponse{}
	if err := json.Unmarshal(rawJSON, loginResp); err != nil {
		return rawJSON, nil, err
	}

	if loginResp.Result.Token != "" {
		c.Token = loginResp.Result.Token
		c.UserID = loginResp.Result.UserID
		c.IsInvestorClient = false
	}

	return rawJSON, loginResp, nil
}

// PlaceOrderParams represents order placement parameters
type PlaceOrderParams struct {
	ExchangeSegment       string  `json:"exchangeSegment"`
	ExchangeInstrumentID  int     `json:"exchangeInstrumentID"`
	ProductType           string  `json:"productType"`
	OrderType             string  `json:"orderType"`
	OrderSide             string  `json:"orderSide"`
	TimeInForce           string  `json:"timeInForce"`
	DisclosedQuantity     int     `json:"disclosedQuantity"`
	OrderQuantity         int     `json:"orderQuantity"`
	LimitPrice            float64 `json:"limitPrice"`
	StopPrice             float64 `json:"stopPrice"`
	OrderUniqueIdentifier string  `json:"orderUniqueIdentifier"`
	APIOrderSource        string  `json:"apiOrderSource"`
	ClientID              string  `json:"clientID,omitempty"`
}

// PlaceOrder places a new order
func (c *XTSConnect) PlaceOrder(params PlaceOrderParams) ([]byte, error) {
	if !c.IsInvestorClient && params.ClientID == "" {
		return nil, fmt.Errorf("clientID is required for non-investor clients")
	}

	return c.post("order.place", params)
}

// ModifyOrderParams represents order modification parameters
type ModifyOrderParams struct {
	AppOrderID                int     `json:"appOrderID"`
	ModifiedProductType       string  `json:"modifiedProductType"`
	ModifiedOrderType         string  `json:"modifiedOrderType"`
	ModifiedOrderQuantity     int     `json:"modifiedOrderQuantity"`
	ModifiedDisclosedQuantity int     `json:"modifiedDisclosedQuantity"`
	ModifiedLimitPrice        float64 `json:"modifiedLimitPrice"`
	ModifiedStopPrice         float64 `json:"modifiedStopPrice"`
	ModifiedTimeInForce       string  `json:"modifiedTimeInForce"`
	OrderUniqueIdentifier     string  `json:"orderUniqueIdentifier"`
	ClientID                  string  `json:"clientID,omitempty"`
}

// ModifyOrder modifies an existing order
func (c *XTSConnect) ModifyOrder(params ModifyOrderParams) ([]byte, error) {
	if !c.IsInvestorClient && params.ClientID == "" {
		return nil, fmt.Errorf("clientID is required for non-investor clients")
	}

	return c.put("order.modify", params)
}

// CancelOrder cancels an order
func (c *XTSConnect) CancelOrder(appOrderID int, orderUniqueIdentifier, clientID string) ([]byte, error) {
	params := map[string]interface{}{
		"appOrderID":            appOrderID,
		"orderUniqueIdentifier": orderUniqueIdentifier,
	}

	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.delete("order.cancel", params)
}

// CancelAllOrders cancels all orders for an instrument
func (c *XTSConnect) CancelAllOrders(exchangeSegment string, exchangeInstrumentID int) ([]byte, error) {
	params := map[string]interface{}{
		"exchangeSegment":      exchangeSegment,
		"exchangeInstrumentID": exchangeInstrumentID,
	}

	if !c.IsInvestorClient {
		params["clientID"] = c.UserID
	}

	return c.post("order.cancelall", params)
}

// GetOrderBook retrieves the order book
func (c *XTSConnect) GetOrderBook(clientID string) ([]byte, error) {
	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("order.status", params)
}

// GetTrade retrieves trade book
func (c *XTSConnect) GetTrade(clientID string) ([]byte, error) {
	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("trades", params)
}

// GetProfile retrieves user profile
func (c *XTSConnect) GetProfile(clientID string) ([]byte, error) {
	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("user.profile", params)
}

// GetBalance retrieves account balance
func (c *XTSConnect) GetBalance(clientID string) ([]byte, error) {
	if !c.IsInvestorClient {
		return nil, fmt.Errorf("balance API available for retail API users only")
	}

	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("user.balance", params)
}

// GetPositionDaywise retrieves day-wise positions
func (c *XTSConnect) GetPositionDaywise(clientID string) ([]byte, error) {
	params := map[string]string{"dayOrNet": "DayWise"}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("portfolio.positions", params)
}

// GetPositionNetwise retrieves net-wise positions
func (c *XTSConnect) GetPositionNetwise(clientID string) ([]byte, error) {
	params := map[string]string{"dayOrNet": "NetWise"}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("portfolio.positions", params)
}

// GetHolding retrieves holdings
func (c *XTSConnect) GetHolding(clientID string) ([]byte, error) {
	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.get("portfolio.holdings", params)
}

// InteractiveLogout logs out from interactive API
func (c *XTSConnect) InteractiveLogout(clientID string) ([]byte, error) {
	params := map[string]string{}
	if !c.IsInvestorClient {
		params["clientID"] = clientID
	}

	return c.delete("user.logout", params)
}

// MarketDataLogout logs out from market data API
func (c *XTSConnect) MarketDataLogout() ([]byte, error) {
	return c.delete("market.logout", map[string]string{})
}

// GetQuote retrieves market quotes
func (c *XTSConnect) GetQuote(instruments []map[string]interface{}, xtsMessageCode int, publishFormat string) ([]byte, error) {
	params := map[string]interface{}{
		"instruments":    instruments,
		"xtsMessageCode": xtsMessageCode,
		"publishFormat":  publishFormat,
	}

	return c.post("market.instruments.quotes", params)
}

// SendSubscription subscribes to market data
func (c *XTSConnect) SendSubscription(instruments []map[string]interface{}, xtsMessageCode int) ([]byte, error) {
	params := map[string]interface{}{
		"instruments":    instruments,
		"xtsMessageCode": xtsMessageCode,
	}

	return c.post("market.instruments.subscription", params)
}

// SendUnsubscription unsubscribes from market data
func (c *XTSConnect) SendUnsubscription(instruments []map[string]interface{}, xtsMessageCode int) ([]byte, error) {
	params := map[string]interface{}{
		"instruments":    instruments,
		"xtsMessageCode": xtsMessageCode,
	}

	return c.put("market.instruments.unsubscription", params)
}

// GetMaster retrieves master data
func (c *XTSConnect) GetMaster(exchangeSegmentList []string) ([]byte, error) {
	params := map[string]interface{}{
		"exchangeSegmentList": exchangeSegmentList,
	}

	return c.post("market.instruments.master", params)
}

// GetExpiryDates retrieves available expiry dates for a given underlying symbol.
// Typical usage for Bank Nifty options:
//
//	exchangeSegment = ExchangeNSEFO
//	series          = "OPTIDX"
//	symbol          = "BANKNIFTY"
func (c *XTSConnect) GetExpiryDates(exchangeSegment, series, symbol string) ([]byte, error) {
	params := map[string]string{
		"exchangeSegment": exchangeSegment,
		"series":          series,
		"symbol":          symbol,
	}

	return c.get("market.instruments.instrument.expirydate", params)
}

// SearchInstrumentsByString searches instruments by a free-form text string.
// This is typically used to look up ExchangeInstrumentID values given a symbol.
func (c *XTSConnect) SearchInstrumentsByString(searchString string) ([]byte, error) {
	params := map[string]string{
		"searchString": searchString,
	}

	return c.get("market.search.instrumentsbystring", params)
}

// GetInstrumentsByID fetches instrument details (e.g. LotSize) by exchange segment and instrument ID.
// Request body: {"source": "WebAPI", "instruments": [{"exchangeSegment": 2, "exchangeInstrumentID": 60254}]}
func (c *XTSConnect) GetInstrumentsByID(source string, instruments []map[string]interface{}) ([]byte, error) {
	params := map[string]interface{}{
		"source":      source,
		"instruments": instruments,
	}
	return c.post("market.search.instrumentsbyid", params)
}

// HTTP request methods
func (c *XTSConnect) get(route string, params interface{}) ([]byte, error) {
	return c.request("GET", route, params)
}

func (c *XTSConnect) post(route string, params interface{}) ([]byte, error) {
	return c.request("POST", route, params)
}

func (c *XTSConnect) put(route string, params interface{}) ([]byte, error) {
	return c.request("PUT", route, params)
}

func (c *XTSConnect) delete(route string, params interface{}) ([]byte, error) {
	return c.request("DELETE", route, params)
}

func (c *XTSConnect) request(method, route string, params interface{}) ([]byte, error) {
	uri, ok := routes[route]
	if !ok {
		return nil, fmt.Errorf("route not found: %s", route)
	}

	fullURL, err := url.JoinPath(c.RootURL, uri)
	if err != nil {
		return nil, err
	}

	var req *http.Request

	switch method {
	case "GET", "DELETE":
		// Add query parameters
		reqURL, err := url.Parse(fullURL)
		if err != nil {
			return nil, err
		}

		if params != nil {
			q := reqURL.Query()
			if paramMap, ok := params.(map[string]string); ok {
				for k, v := range paramMap {
					q.Add(k, v)
				}
			} else if paramMap, ok := params.(map[string]interface{}); ok {
				for k, v := range paramMap {
					q.Add(k, fmt.Sprint(v))
				}
			}
			reqURL.RawQuery = q.Encode()
		}

		req, err = http.NewRequest(method, reqURL.String(), nil)
		if err != nil {
			return nil, err
		}

	case "POST", "PUT":
		var body []byte
		if params != nil {
			body, err = json.Marshal(params)
			if err != nil {
				return nil, err
			}
		}

		req, err = http.NewRequest(method, fullURL, bytes.NewBuffer(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
	}

	if c.Token != "" {
		req.Header.Set("Authorization", c.Token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if c.Debug {
		fmt.Printf("Response: %d %s\n", resp.StatusCode, string(body))
	}

	// Check for errors
	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		if err := json.Unmarshal(body, &errResp); err == nil {
			if desc, ok := errResp["description"].(string); ok {
				return nil, fmt.Errorf("API error: %s | response: %s", desc, string(body))
			}
		}
		return nil, fmt.Errorf("HTTP error: %d | response: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// Helper function to convert int to string for query params
func intToString(i int) string {
	return strconv.Itoa(i)
}
