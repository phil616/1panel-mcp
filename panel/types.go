package panel

type EmptyData struct{}

type PageRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type PageData[T any] struct {
	Total int `json:"total"`
	Items []T `json:"items"`
}

type GroupSearchRequest struct {
	Type string `json:"type"`
}

type Group struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	IsDefault bool   `json:"isDefault"`
}

type WebsiteSearchRequest struct {
	Name           string `json:"name,omitempty"`
	Order          string `json:"order"`
	OrderBy        string `json:"orderBy"`
	Page           int    `json:"page"`
	PageSize       int    `json:"pageSize"`
	Type           string `json:"type,omitempty"`
	WebsiteGroupID int    `json:"websiteGroupId,omitempty"`
}

type WebsiteSummary struct {
	ID            int    `json:"id"`
	PrimaryDomain string `json:"primaryDomain"`
	Type          string `json:"type"`
	Alias         string `json:"alias"`
	Status        string `json:"status"`
	Protocol      string `json:"protocol"`
	Remark        string `json:"remark"`
	SitePath      string `json:"sitePath"`
	SSLStatus     string `json:"sslStatus"`
}

type Website struct {
	ID             int             `json:"id"`
	PrimaryDomain  string          `json:"primaryDomain"`
	Type           string          `json:"type"`
	Alias          string          `json:"alias"`
	Status         string          `json:"status"`
	Protocol       string          `json:"protocol"`
	Remark         string          `json:"remark"`
	Proxy          string          `json:"proxy"`
	HttpConfig     string          `json:"httpConfig"`
	WebSiteGroupID int             `json:"webSiteGroupId"`
	WebSiteSSLID   int             `json:"webSiteSSLId"`
	IPV6           bool            `json:"IPV6"`
	Domains        []WebsiteDomain `json:"domains"`
	SitePath       string          `json:"sitePath"`
}

type WebsiteDomain struct {
	ID        int    `json:"id,omitempty"`
	WebsiteID int    `json:"websiteId,omitempty"`
	Domain    string `json:"domain"`
	Port      int    `json:"port,omitempty"`
	SSL       bool   `json:"ssl"`
}

type WebsiteCreateRequest struct {
	Alias          string          `json:"alias"`
	AppType        string          `json:"appType,omitempty"`
	Domains        []WebsiteDomain `json:"domains,omitempty"`
	EnableSSL      bool            `json:"enableSSL,omitempty"`
	IPV6           bool            `json:"IPV6,omitempty"`
	Name           string          `json:"name,omitempty"`
	Port           int             `json:"port,omitempty"`
	Proxy          string          `json:"proxy,omitempty"`
	ProxyType      string          `json:"proxyType,omitempty"`
	Remark         string          `json:"remark,omitempty"`
	SiteDir        string          `json:"siteDir,omitempty"`
	Type           string          `json:"type"`
	WebSiteGroupID int             `json:"webSiteGroupID"`
}

type WebsiteUpdateRequest struct {
	ID             int    `json:"id"`
	PrimaryDomain  string `json:"primaryDomain"`
	Remark         string `json:"remark,omitempty"`
	WebSiteGroupID int    `json:"webSiteGroupID,omitempty"`
	Favorite       *bool  `json:"favorite,omitempty"`
}

type WebsiteDeleteRequest struct {
	ID           int  `json:"id"`
	DeleteApp    bool `json:"deleteApp,omitempty"`
	DeleteBackup bool `json:"deleteBackup,omitempty"`
	DeleteDB     bool `json:"deleteDB,omitempty"`
	ForceDelete  bool `json:"forceDelete,omitempty"`
}

type WebsiteOperateRequest struct {
	ID      int    `json:"id"`
	Operate string `json:"operate,omitempty"`
}

type WebsiteDomainCreateRequest struct {
	WebsiteID int             `json:"websiteID"`
	Domains   []WebsiteDomain `json:"domains"`
}

type WebsiteDomainUpdateRequest struct {
	ID  int  `json:"id"`
	SSL bool `json:"ssl"`
}

type WebsiteDomainDeleteRequest struct {
	ID int `json:"id"`
}

type WebsiteProxyRequest struct {
	ID int `json:"id"`
}

type WebsiteProxy struct {
	ID               int    `json:"id"`
	Enable           bool   `json:"enable"`
	Cache            bool   `json:"cache"`
	CacheTime        int    `json:"cacheTime"`
	CacheUnit        string `json:"cacheUnit"`
	ServerCacheTime  int    `json:"serverCacheTime"`
	ServerCacheUnit  string `json:"serverCacheUnit"`
	Name             string `json:"name"`
	Modifier         string `json:"modifier"`
	Match            string `json:"match"`
	ProxyPass        string `json:"proxyPass"`
	ProxyHost        string `json:"proxyHost"`
	Content          string `json:"content"`
	FilePath         string `json:"filePath"`
	SNI              bool   `json:"sni"`
	ProxySSLName     string `json:"proxySSLName"`
	SSLVerify        bool   `json:"sslVerify"`
	CORS             bool   `json:"cors"`
	AllowOrigins     string `json:"allowOrigins"`
	AllowMethods     string `json:"allowMethods"`
	AllowHeaders     string `json:"allowHeaders"`
	AllowCredentials bool   `json:"allowCredentials"`
	Preflight        bool   `json:"preflight"`
}

type WebsiteProxyConfig struct {
	ID               int               `json:"id"`
	AllowCredentials bool              `json:"allowCredentials,omitempty"`
	AllowHeaders     string            `json:"allowHeaders,omitempty"`
	AllowMethods     string            `json:"allowMethods,omitempty"`
	AllowOrigins     string            `json:"allowOrigins,omitempty"`
	Cache            bool              `json:"cache,omitempty"`
	CacheTime        int               `json:"cacheTime,omitempty"`
	CacheUnit        string            `json:"cacheUnit,omitempty"`
	Content          string            `json:"content,omitempty"`
	CORS             bool              `json:"cors,omitempty"`
	Enable           bool              `json:"enable,omitempty"`
	FilePath         string            `json:"filePath,omitempty"`
	Match            string            `json:"match"`
	Modifier         string            `json:"modifier,omitempty"`
	Name             string            `json:"name"`
	Operate          string            `json:"operate"`
	Preflight        bool              `json:"preflight,omitempty"`
	ProxyHost        string            `json:"proxyHost"`
	ProxyPass        string            `json:"proxyPass"`
	ProxySSLName     string            `json:"proxySSLName,omitempty"`
	Replaces         map[string]string `json:"replaces,omitempty"`
	ServerCacheTime  int               `json:"serverCacheTime,omitempty"`
	ServerCacheUnit  string            `json:"serverCacheUnit,omitempty"`
	SNI              bool              `json:"sni,omitempty"`
	SSLVerify        bool              `json:"sslVerify,omitempty"`
}

type WebsiteProxyDeleteRequest struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type WebsiteProxyStatusUpdateRequest struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type NginxProxyUpdateRequest struct {
	Content   string `json:"content"`
	Name      string `json:"name"`
	WebsiteID int    `json:"websiteID"`
}

type WebsiteSSLSearchRequest struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	Domain        string `json:"domain,omitempty"`
	AcmeAccountID string `json:"acmeAccountID,omitempty"`
	Order         string `json:"order,omitempty"`
	OrderBy       string `json:"orderBy,omitempty"`
}

type AcmeAccount struct {
	ID      int    `json:"id"`
	Email   string `json:"email"`
	Type    string `json:"type"`
	URL     string `json:"url"`
	KeyType string `json:"keyType"`
}

type DNSAccount struct {
	ID            int               `json:"id"`
	Name          string            `json:"name"`
	Type          string            `json:"type"`
	Authorization map[string]string `json:"authorization"`
}

type WebsiteSSL struct {
	ID            int         `json:"id"`
	PrimaryDomain string      `json:"primaryDomain"`
	Provider      string      `json:"provider"`
	Type          string      `json:"type"`
	Status        string      `json:"status"`
	Message       string      `json:"message"`
	ExpireDate    string      `json:"expireDate"`
	StartDate     string      `json:"startDate"`
	AutoRenew     bool        `json:"autoRenew"`
	KeyType       string      `json:"keyType"`
	DNSAccountID  int         `json:"dnsAccountId"`
	AcmeAccountID int         `json:"acmeAccountId"`
	DNSAccount    DNSAccount  `json:"dnsAccount"`
	AcmeAccount   AcmeAccount `json:"acmeAccount"`
}

type WebsiteSSLCreateRequest struct {
	AcmeAccountID int    `json:"acmeAccountId"`
	Apply         bool   `json:"apply,omitempty"`
	AutoRenew     bool   `json:"autoRenew,omitempty"`
	Description   string `json:"description,omitempty"`
	DNSAccountID  int    `json:"dnsAccountId,omitempty"`
	DisableCNAME  bool   `json:"disableCNAME,omitempty"`
	ExecShell     bool   `json:"execShell,omitempty"`
	IsIP          bool   `json:"isIp,omitempty"`
	KeyType       string `json:"keyType,omitempty"`
	Nameserver1   string `json:"nameserver1,omitempty"`
	Nameserver2   string `json:"nameserver2,omitempty"`
	OtherDomains  string `json:"otherDomains,omitempty"`
	PrimaryDomain string `json:"primaryDomain"`
	Provider      string `json:"provider"`
	SkipDNS       bool   `json:"skipDNS,omitempty"`
}

type WebsiteSSLUpdateRequest struct {
	ID            int    `json:"id"`
	AcmeAccountID int    `json:"acmeAccountId,omitempty"`
	Apply         bool   `json:"apply,omitempty"`
	AutoRenew     bool   `json:"autoRenew,omitempty"`
	Description   string `json:"description,omitempty"`
	DNSAccountID  int    `json:"dnsAccountId,omitempty"`
	DisableCNAME  bool   `json:"disableCNAME,omitempty"`
	ExecShell     bool   `json:"execShell,omitempty"`
	KeyType       string `json:"keyType,omitempty"`
	Nameserver1   string `json:"nameserver1,omitempty"`
	Nameserver2   string `json:"nameserver2,omitempty"`
	OtherDomains  string `json:"otherDomains,omitempty"`
	PrimaryDomain string `json:"primaryDomain"`
	Provider      string `json:"provider"`
	SkipDNS       bool   `json:"skipDNS,omitempty"`
}

type WebsiteSSLApplyRequest struct {
	ID           int      `json:"ID"`
	DisableLog   bool     `json:"disableLog,omitempty"`
	Nameservers  []string `json:"nameservers,omitempty"`
	SkipDNSCheck bool     `json:"skipDNSCheck,omitempty"`
}

type BatchDeleteRequest struct {
	IDs []int `json:"ids"`
}

type WebsiteHTTPSOp struct {
	Enable                bool   `json:"enable"`
	HTTPConfig            string `json:"httpConfig,omitempty"`
	Type                  string `json:"type,omitempty"`
	WebsiteID             int    `json:"websiteId"`
	WebsiteSSLID          int    `json:"websiteSSLId,omitempty"`
	HSTS                  bool   `json:"hsts,omitempty"`
	HSTSIncludeSubDomains bool   `json:"hstsIncludeSubDomains,omitempty"`
	Algorithm             string `json:"algorithm,omitempty"`
	Certificate           string `json:"certificate,omitempty"`
	CertificatePath       string `json:"certificatePath,omitempty"`
	PrivateKey            string `json:"privateKey,omitempty"`
	PrivateKeyPath        string `json:"privateKeyPath,omitempty"`
}

type DNSAccountCreateRequest struct {
	Authorization map[string]string `json:"authorization"`
	Name          string            `json:"name"`
	Type          string            `json:"type"`
}

type DNSAccountUpdateRequest struct {
	ID            int               `json:"id"`
	Authorization map[string]string `json:"authorization"`
	Name          string            `json:"name"`
	Type          string            `json:"type"`
}

type ResourceIDRequest struct {
	ID int `json:"id"`
}
