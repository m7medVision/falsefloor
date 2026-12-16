package query

type Handlers struct {
	Users       ListUsersHandler
	Config      GetConfigHandler
	LegacyStaff ListLegacyStaffHandler
}
