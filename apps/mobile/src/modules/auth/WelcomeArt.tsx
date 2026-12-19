import { StyleSheet, View } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';

import { colors, Icon, radius, shadows, spacing, Text, tints } from '@bora/ui';

import { useTranslation } from '@/shared/i18n';

/** Cartas do swipe na tela de entrada. Só ilustração: o leitor de tela pula. */
export function WelcomeArt() {
  const { t } = useTranslation();
  return (
    <View style={styles.stage} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
      <View style={styles.deck}>
        <View style={[styles.card, styles.back, { backgroundColor: tints.periwinkle.tint, transform: [{ rotate: '-9deg' }] }]} />
        <View style={[styles.card, styles.back, { backgroundColor: tints.peach.tint, transform: [{ rotate: '7deg' }] }]} />
        <View style={[styles.card, styles.front]}>
          <View style={styles.photo}>
            <Svg style={styles.hills} viewBox="0 0 190 120" preserveAspectRatio="none">
              <Circle cx="140" cy="40" r="17" fill={colors.surface} opacity={0.75} />
              <Path d="M0 120V76c28-18 54-18 80-3s50 14 68-4 32-14 42-8v59z" fill={tints.mint.tone} opacity={0.5} />
              <Path d="M0 120V98c34-14 70-12 100 0s60 9 90-3v25z" fill={tints.mint.tone} />
            </Svg>
            <View style={styles.tag}>
              <Text variant="micro">{t('auth.art.category')}</Text>
            </View>
          </View>
          <View style={styles.info}>
            <Text variant="subheading">Pão de Açúcar</Text>
            <Text variant="micro" color="muted">
              Urca · 2–3 h
            </Text>
          </View>
        </View>
        <View style={[styles.action, styles.skip]}>
          <Icon name="close" size={24} strokeWidth={2.4} color={colors.inkSecondary} />
        </View>
        <View style={[styles.action, styles.add]}>
          <Icon name="heart" size={28} strokeWidth={2.2} color={colors.onPrimary} />
        </View>
      </View>
    </View>
  );
}

const cardWidth = 190;
const cardHeight = 256;

const styles = StyleSheet.create({
  stage: { flexGrow: 1, minHeight: cardHeight + spacing.xxxl, alignItems: 'center', justifyContent: 'center' },
  deck: { width: cardWidth, height: cardHeight },
  card: { position: 'absolute', width: cardWidth, height: cardHeight, borderRadius: 26 },
  back: { height: cardHeight - 12 },
  front: { backgroundColor: colors.surface, boxShadow: shadows.card },
  photo: {
    height: 170,
    borderTopLeftRadius: 26,
    borderTopRightRadius: 26,
    overflow: 'hidden',
    backgroundColor: tints.mint.tint,
  },
  hills: { position: 'absolute', left: 0, bottom: 0, width: cardWidth, height: 120 },
  tag: {
    position: 'absolute',
    left: spacing.md,
    top: spacing.md,
    height: 24,
    paddingHorizontal: 10,
    justifyContent: 'center',
    borderRadius: radius.pill,
    backgroundColor: colors.surface,
  },
  info: { paddingVertical: spacing.md, paddingHorizontal: spacing.md + 2, gap: spacing.xxs },
  action: { position: 'absolute', alignItems: 'center', justifyContent: 'center', borderRadius: radius.pill },
  skip: {
    left: -46,
    bottom: 12,
    width: 58,
    height: 58,
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    boxShadow: shadows.soft,
  },
  add: { right: -50, bottom: 28, width: 66, height: 66, backgroundColor: colors.primary, boxShadow: shadows.primary },
});
