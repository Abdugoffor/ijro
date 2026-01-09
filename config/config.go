package config

import "ijro-nazorat/helper"

var (
	TracksolidProURL    = helper.ENV("TRACKSOLIDPRO_URL") // masalan: https://hk-open.tracksolidpro.com/route/rest
	TracksolidProAppKey = helper.ENV("TRACKSOLIDPRO_APP_KEY")
	TracksolidProSecret = helper.ENV("TRACKSOLIDPRO_APP_SECRET")
)
