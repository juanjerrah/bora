import { Stack } from 'expo-router';

import { colors } from '@bora/ui';

export default function SignInLayout() {
  return <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.surface } }} />;
}
