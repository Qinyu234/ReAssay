package modelserver

import "reassay/llm"

type endpointRule struct {
	raw      string
	loopback bool
}

func newEndpointPolicy(cfg Config) (*endpointPolicy, error) {
	rules, err := parseEndpointRules(cfg.ProviderEndpoints)
	if err != nil {
		return nil, err
	}
	credentials, err := parseEndpointCredentials(cfg.ProviderCredentials)
	if err != nil {
		return nil, err
	}
	return &endpointPolicy{base: defaultClient(cfg.Client),
		rules: rules, credentials: credentials, clients: map[string]*llm.Client{}}, nil
}
func parseEndpointRules(values []string) ([]endpointRule, error) {
	rules := make([]endpointRule, 0, len(values))
	for _, value := range values {
		rule, err := parseEndpointRule(value)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}
func parseEndpointCredentials(values map[string]string) (result1 map[string]string, result2 error) {
	__ractx := &_ra6de41792Ctx{v0: values}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra6de41792RecoverReturn(value)
	}()
	defer func() {
		_ra6de41792RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6de41792Ctx struct {
	v0     map[string]string
	t1     map[string]string
	t2     error
	v3     map[string]string
	v4     string
	v5     string
	v6     endpointRule
	v7     error
	defers []func()
	t9     map[string]string
}

func (__ractx *_ra6de41792Ctx) _ra6de41792Step1() {
	__ractx.v3 = map[string]string{}
}
func (__ractx *_ra6de41792Ctx) _ra6de41792RangeValue3() {
	__ractx.t9 = __ractx.v0
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Step5() {
	__ractx.v6, __ractx.v7 = parseEndpointRule(__ractx.v4)
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Then8() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_ra6de41792Return)
	}
}
func (__ractx *_ra6de41792Ctx) _ra6de41792If6() {
	if __ractx._ra6de41792Cond7() {
		__ractx._ra6de41792Then8()
	}
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Cond10() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra6de41792Ctx) _ra6de41792Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, fail(errInvalid, "credential for %s must not be empty", __ractx.v6.raw)
		panic(_ra6de41792Return)
	}
}
func (__ractx *_ra6de41792Ctx) _ra6de41792If9() {
	if __ractx._ra6de41792Cond10() {
		__ractx._ra6de41792Then11()
	}
}
