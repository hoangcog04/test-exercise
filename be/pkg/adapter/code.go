package adapter

type OSRMCode string

const (
	CodeOk              OSRMCode = "Ok"
	CodeInvalidURL      OSRMCode = "InvalidUrl"
	CodeInvalidService  OSRMCode = "InvalidService"
	CodeInvalidVersion  OSRMCode = "InvalidVersion"
	CodeInvalidOptions  OSRMCode = "InvalidOptions"
	CodeInvalidQuery    OSRMCode = "InvalidQuery"
	CodeInvalidValue    OSRMCode = "InvalidValue"
	CodeNoSegment       OSRMCode = "NoSegment"
	CodeTooBig          OSRMCode = "TooBig"
	CodeDisabledDataset OSRMCode = "DisabledDataset"
	CodeNoRoute         OSRMCode = "NoRoute"
)
