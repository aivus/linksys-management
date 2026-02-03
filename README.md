# "bad argument #4 to 'ipaddress' (number expected, got nil)" error

Fix of `bad argument #4 to 'ipaddress' (number expected, got nil)` error from `GetPortRangeForwardingRules` call

Override all the rules of port range forwarding with empty array by callig `SetPortRangeForwardingRules` with empty array
