// Package clubtime gives the time in Ufa, where the club is.
package clubtime

import "time"

// Zone is fixed, so it does not need the time zone database, which the production image does not have.
var Zone = time.FixedZone("Asia/Yekaterinburg", 5*60*60)

func Now() time.Time { return time.Now().In(Zone) }
