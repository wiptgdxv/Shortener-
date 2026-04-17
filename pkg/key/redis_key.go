package key

import "fmt"

const RedisBuzzerKey = "camellia:shortener:buzzer"
const RedisShortUrlKey = "camellia:shortener:short_url"
const RedisShortUrlExpireAtKeyPrefix = "camellia:shortener:expire_at"
const RedisShortUrlExpireMarkerKeyPrefix = "camellia:shortener:expire_marker"

func ShortUrlExpireAtKey(code string) string {
	return fmt.Sprintf("%s:%s", RedisShortUrlExpireAtKeyPrefix, code)
}

func ShortUrlExpireMarkerKey(code string) string {
	return fmt.Sprintf("%s:%s", RedisShortUrlExpireMarkerKeyPrefix, code)
}
