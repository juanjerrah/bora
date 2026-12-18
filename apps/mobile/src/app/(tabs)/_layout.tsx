import { Tabs } from 'expo-router';
import type { ColorValue } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { colors, fontFamily, Icon, type IconName } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

function tabIcon(name: IconName) {
  function TabIcon({ color }: { color: ColorValue }) {
    return <Icon name={name} size={24} color={color} />;
  }
  return TabIcon;
}

export default function TabsLayout() {
  const { t } = useTranslation();
  const insets = useSafeAreaInsets();
  return (
    <Tabs
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.muted,
        // Barra mais alta que o padrão, como no design (84 px com a área segura).
        tabBarStyle: {
          backgroundColor: colors.surface,
          borderTopColor: colors.border,
          height: 70 + insets.bottom,
          paddingTop: 8,
        },
        tabBarLabelStyle: { fontFamily: fontFamily.bold, fontSize: 12, lineHeight: 16 },
      }}
    >
      <Tabs.Screen name="index" options={{ title: t('tabs.explore'), tabBarIcon: tabIcon('compass') }} />
      <Tabs.Screen name="roteiros" options={{ title: t('tabs.itineraries'), tabBarIcon: tabIcon('map') }} />
      <Tabs.Screen name="perfil" options={{ title: t('tabs.profile'), tabBarIcon: tabIcon('user') }} />
    </Tabs>
  );
}
