import { queryOptions } from '@tanstack/react-query';

import { call } from './api/call';
import { authApi } from './session';
import { userKey } from './userData';

/** Pontos, nível e conquistas da pessoa. A API calcula na hora. */
export const rewardsQuery = () =>
  queryOptions({ queryKey: userKey('rewards'), queryFn: () => call(authApi.GET('/v1/rewards/me')) });
