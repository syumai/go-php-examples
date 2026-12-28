GPHP ?= go tool gphp
GUEST = pecl:ds,pecl:igbinary,pecl:brotli
MIXED = pecl:ds,pecl:igbinary,pecl:lzf,pie:pecl/uuid

.PHONY: test test-native

test:
	mkdir -p bin
	test "$$($(GPHP) run -ext $(GUEST) itinerary.php)" = 'Kanda -> Ueno -> Asakusa'
	$(GPHP) build -ext $(GUEST) -o bin/itinerary itinerary.php
	test "$$(bin/itinerary 東京 Ueno 東京)" = '東京 -> Ueno'

test-native:
	mkdir -p bin
	@set -e; for mode in link load; do \
		echo "Checking $$mode"; \
		GPHPNATIVE=$$mode $(GPHP) build -ext $(MIXED) -o bin/trip-$$mode itinerary.php; \
		bin/trip-$$mode > bin/result; \
		grep -Eq '^Trip [0-9a-fA-F-]{36}$$' bin/result; \
		grep -Fx 'Kanda -> Ueno -> Asakusa' bin/result; \
	done
