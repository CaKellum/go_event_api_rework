package netops

type HTTPCode int

const (
	Continue HTTPCode = iota
	SwitchingProtocols
	Processing
	EarlyHints
	Ok
	Created
	Accepted
	NonAuthoritativeInfo
	NoContent
	ResetContent
	PartialContent
	MultiStatus
	AlreadyReported
	IMUsed
	MultipleChoices
	MovedPermanently
	Found
	SeeOther
	NotModified
	UseProxy
	Unused
	TeporaryRedirect
	PermanentRedirect
	BaddRequest
	Unauthorized
	PaymentRequired
	Forbidden
	notFound
	MethodNotAllowed
	NotAccetable
	ProxyAuthenticationRequired
	RequestTimedOut
	Conflict
	Gone
	LengthRequired
	PreconditionFailed
	ContentTooLarge
	URITooLong
	UnsuportedMediaType
	RangeNotSatisfiable
	ExpectationFailed
	ImATeaPot
	MisdirectedRequest
	UnProcessableContent
	Locked
	FailedDependency
	TooEarly
	UpgradeRequired
	PreconditionRequired
	TooManyRequests
	RequestHeaderFieldsTooLarge
	UnavailableForLeagalReasons
	InternalServerError
	NotImplemented
	BadGateway
	ServiceUnavailable
	GatwayTimeout
	HTTPVersionNotSupported
	VariantAlsoNegotiates
	InsufficeintStorage
	LoopDetected
	NotExtended
	NetworkAuthenticationRequired
)

func FromInteger(hc int) HTTPCode {
	return ImATeaPot
}

func (hc HTTPCode) Message() string {
	return "message not implemented"
}

func (hc HTTPCode) Code() int {
	return 418
}
