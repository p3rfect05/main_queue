package redis

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"strconv"
)

const luaAcquireScript = `
local src, dest = KEYS[1], KEYS[2]
local n = tonumber(ARGV[1]) or 0
if n <= 0 then return 0 end
local popped = redis.call('SPOP', src, n)      -- массив или nil/строка
if not popped then return 0 end
if type(popped) == 'string' then popped = {popped} end
if #popped == 0 then return 0 end
redis.call('SADD', dest, unpack(popped))
return popped

`

const inflightMessageQueueKey = "inflight-messages"

func (s *Storage) GetEntriesIdsByPriority(ctx context.Context, priority int) ([]uuid.UUID, error) {
	vals, err := s.redis.Eval(ctx, luaAcquireScript, []string{messageQueueKey + strconv.Itoa(priority), inflightMessageQueueKey}, 1).Result()

	if err != nil {
		return nil, fmt.Errorf("get entries id by priority from redis: %w", err)
	}

	arr, ok := vals.([]any)

	if !ok {
		return nil, fmt.Errorf("error casting any to []any members set redis")
	}

	res := make([]uuid.UUID, 0, len(arr))

	for _, v := range arr {
		uuidValBytes, ok := v.(string)

		if !ok {
			return nil, fmt.Errorf("error casting any member to string redis")
		}

		uuidVal, err := uuid.Parse(uuidValBytes)

		if err != nil {
			return nil, fmt.Errorf("get entries id by priority from redis: %w", err)
		}

		res = append(res, uuidVal)
	}

	return res, nil
}
