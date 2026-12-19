import {
  PlusJakartaSans_400Regular,
  PlusJakartaSans_500Medium,
  PlusJakartaSans_600SemiBold,
  PlusJakartaSans_700Bold,
  PlusJakartaSans_800ExtraBold,
  useFonts,
} from '@expo-google-fonts/plus-jakarta-sans';
import { QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { StyleSheet } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { colors } from '@bora/ui';

import { queryClient } from '@/shared/api/queryClient';
import { initI18n } from '@/shared/i18n';
import { restoreSession, useSession } from '@/shared/session';
import { watchAccountMerge } from '@/shared/userData';

// Raiz de composição do app: o único lugar (com src/app) que junta os módulos.
initI18n();
void SplashScreen.preventAutoHideAsync();
void restoreSession();
watchAccountMerge();

export default function RootLayout() {
  const [fontsLoaded, fontError] = useFonts({
    PlusJakartaSans_400Regular,
    PlusJakartaSans_500Medium,
    PlusJakartaSans_600SemiBold,
    PlusJakartaSans_700Bold,
    PlusJakartaSans_800ExtraBold,
  });
  const { status, user } = useSession();
  const ready = (fontsLoaded || !!fontError) && status !== 'loading';

  const hasAccount = !!user && !user.anonymous;
  const onboarding = !!user?.needs_onboarding;
  const inApp = !!user && !onboarding;

  useEffect(() => {
    if (ready) void SplashScreen.hideAsync();
  }, [ready]);

  if (!ready) return null;

  return (
    <GestureHandlerRootView style={styles.root}>
      <QueryClientProvider client={queryClient}>
        <SafeAreaProvider>
          <StatusBar style="dark" />
          <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.surface } }}>
            {/* Entrar, terminar o cadastro e sair só mudam a sessão; estas regras trocam a tela. */}
            <Stack.Protected guard={inApp} redirectTo={onboarding ? 'cadastro' : 'entrar'}>
              <Stack.Screen name="(tabs)" />
              <Stack.Screen name="busca" options={{ animation: 'fade' }} />
              <Stack.Screen name="destinos" />
              <Stack.Screen name="destino/[id]" />
              <Stack.Screen name="passeio/[id]" />
              <Stack.Screen name="descobrir/[id]" options={{ gestureEnabled: false }} />
              <Stack.Screen name="roteiro" />
            </Stack.Protected>
            <Stack.Protected guard={hasAccount && !onboarding} redirectTo={onboarding ? 'cadastro' : 'entrar'}>
              <Stack.Screen name="editar-perfil" options={{ presentation: 'modal' }} />
            </Stack.Protected>
            <Stack.Protected guard={onboarding} redirectTo={inApp ? '(tabs)' : 'entrar'}>
              <Stack.Screen name="cadastro" options={{ gestureEnabled: false }} />
            </Stack.Protected>
            <Stack.Protected guard={!hasAccount} redirectTo={onboarding ? 'cadastro' : '(tabs)'}>
              <Stack.Screen name="entrar" />
            </Stack.Protected>
          </Stack>
        </SafeAreaProvider>
      </QueryClientProvider>
    </GestureHandlerRootView>
  );
}

const styles = StyleSheet.create({ root: { flex: 1 } });
