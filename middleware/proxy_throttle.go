package middleware

var proxyThrottleCap chan uint8

func ProxyThrottleInit(cap int) {
	proxyThrottleCap = make(chan uint8, cap)
}

func ProxyThrottleLock() bool {
	if proxyThrottleCap == nil {
		return true
	}

	select {
	case proxyThrottleCap <- 0:
		return true
	default:
		return false

	}
}

func ProxyThrottleUnlock() {
	if proxyThrottleCap == nil {
		return
	}

	<-proxyThrottleCap
}
