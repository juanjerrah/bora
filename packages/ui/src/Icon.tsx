import type { ColorValue } from 'react-native';
import Svg, { Circle, Path, Rect } from 'react-native-svg';

import { colors } from './tokens';

/** Ícones de traço usados nas telas do design (24×24, traço arredondado). */
const glyphs = {
  compass: (
    <>
      <Circle cx="12" cy="12" r="9" />
      <Path d="m15.5 8.5-2 5-5 2 2-5z" />
    </>
  ),
  map: (
    <>
      <Path d="M9 4 3 6v14l6-2 6 2 6-2V4l-6 2-6-2z" />
      <Path d="M9 4v14M15 6v14" />
    </>
  ),
  user: (
    <>
      <Circle cx="12" cy="8" r="4" />
      <Path d="M4 21a8 8 0 0 1 16 0" />
    </>
  ),
  search: (
    <>
      <Circle cx="11" cy="11" r="7" />
      <Path d="m20 20-3.5-3.5" />
    </>
  ),
  pin: (
    <>
      <Path d="M12 21s-7-6.2-7-11a7 7 0 0 1 14 0c0 4.8-7 11-7 11z" />
      <Circle cx="12" cy="10" r="2.5" />
    </>
  ),
  navigation: <Path d="M3 11 21 3l-8 18-2-8z" />,
  locate: (
    <>
      <Circle cx="12" cy="12" r="7" />
      <Circle cx="12" cy="12" r="2" />
      <Path d="M12 2v3M12 19v3M2 12h3M19 12h3" />
    </>
  ),
  heart: <Path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z" />,
  close: <Path d="M6 6l12 12M18 6 6 18" />,
  undo: (
    <>
      <Path d="M9 14 4 9l5-5" />
      <Path d="M4 9h10a6 6 0 0 1 0 12h-3" />
    </>
  ),
  clock: (
    <>
      <Circle cx="12" cy="12" r="9" />
      <Path d="M12 7v5l3 2" />
    </>
  ),
  sun: (
    <>
      <Circle cx="12" cy="12" r="4" />
      <Path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
    </>
  ),
  info: (
    <>
      <Circle cx="12" cy="12" r="9" />
      <Path d="M12 11v5M12 8h.01" />
    </>
  ),
  mail: (
    <>
      <Rect x="3" y="5" width="18" height="14" rx="2" />
      <Path d="m3 7 9 6 9-6" />
    </>
  ),
  lock: (
    <>
      <Rect x="5" y="11" width="14" height="9" rx="2.5" />
      <Path d="M8 11V8a4 4 0 0 1 8 0v3" />
    </>
  ),
  star: <Path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-2.9-5.6 2.9 1.1-6.2L3 9.6l6.2-.9z" />,
  check: <Path d="m5 12 5 5 9-10" />,
  chevronRight: <Path d="m9 6 6 6-6 6" />,
  chevronLeft: <Path d="m15 6-6 6 6 6" />,
  plus: <Path d="M12 5v14M5 12h14" />,
  minus: <Path d="M5 12h14" />,
  alert: (
    <>
      <Path d="M12 3 2 20h20z" />
      <Path d="M12 10v4M12 17h.01" />
    </>
  ),
  exclamation: <Path d="M12 6v7M12 17h.01" />,
  sliders: (
    <>
      <Path d="M4 7h10M18 7h2M4 17h4M12 17h8" />
      <Circle cx="16" cy="7" r="2" />
      <Circle cx="10" cy="17" r="2" />
    </>
  ),
  grip: <Path d="M9 6h.01M9 12h.01M9 18h.01M15 6h.01M15 12h.01M15 18h.01" />,
  more: <Path d="M6 12h.01M12 12h.01M18 12h.01" />,
  trending: (
    <>
      <Path d="M3 17 9 11l4 4 8-8" />
      <Path d="M15 7h6v6" />
    </>
  ),
  thumbsUp: (
    <>
      <Path d="M7 11v9H4a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1z" />
      <Path d="m7 11 4-8a2.5 2.5 0 0 1 2.5 2.5V9H19a2 2 0 0 1 2 2.4l-1.4 7A2 2 0 0 1 17.6 20H7" />
    </>
  ),
  camera: (
    <>
      <Path d="M4 8h3l2-3h6l2 3h3a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1z" />
      <Circle cx="12" cy="13.5" r="3.5" />
    </>
  ),
  flag: <Path d="M5 21V4M5 4h13l-3 4.5 3 4.5H5" />,
  shield: <Path d="M12 3 5 6v5c0 4.6 2.9 8.3 7 10 4.1-1.7 7-5.4 7-10V6z" />,
  globe: (
    <>
      <Circle cx="12" cy="12" r="9" />
      <Path d="M3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3z" />
    </>
  ),
  help: (
    <>
      <Circle cx="12" cy="12" r="9" />
      <Path d="M9.5 9.5a2.5 2.5 0 1 1 3.6 2.3c-.7.4-1.1.9-1.1 1.7M12 16.5h.01" />
    </>
  ),
  logOut: <Path d="M14 4H6a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h8M10 12h10M17 8.5l3.5 3.5-3.5 3.5" />,
  sunset: <Path d="M3 18h18M7 14a5 5 0 0 1 10 0M12 3v4M5 7l1.5 1.5M19 7l-1.5 1.5M8 21h8" />,
  umbrella: <Path d="M4 12a8 8 0 0 1 16 0zM12 4V3M12 12v9M8 21h8" />,
  tree: <Path d="M12 3 6.5 10.5H9L5 17h14l-4-6.5h2.5zM12 17v4" />,
  museum: <Path d="M3 9l9-5 9 5zM6 9v8M10 9v8M14 9v8M18 9v8M4 20h16" />,
  fork: <Path d="M7 3v8M5 3v5a2 2 0 0 0 4 0V3M7 11v10M17 3c-2 0-3 3-3 6s1 4 3 4v8" />,
  mountain: <Path d="M3 19 9.5 7l4 7.5 2-3.5L21 19z" />,
  castle: <Path d="M5 21V6h3v3h2.5V6h3v3H16V6h3v15zM10 21v-4a2 2 0 0 1 4 0v4" />,
  palette: (
    <>
      <Path d="M12 3a9 9 0 0 0 0 18c1.6 0 2.2-1.2 1.7-2.4-.6-1.4.3-2.6 1.8-2.6H18a3 3 0 0 0 3-3c0-5.5-4-10-9-10z" />
      <Path d="M7.5 12h.01M10 7.5h.01M15 8h.01" />
    </>
  ),
  moon: <Path d="M20 14.5A8.5 8.5 0 1 1 9.5 4 7 7 0 0 0 20 14.5z" />,
  bag: <Path d="M5 8h14l-1 12H6zM9 11V7a3 3 0 0 1 6 0v4" />,
  arrowLeft: <Path d="M19 12H5M11 18l-6-6 6-6" />,
} as const;

export type IconName = keyof typeof glyphs;

export type IconProps = {
  name: IconName;
  size?: number;
  color?: ColorValue;
  strokeWidth?: number;
  /** Pinta o miolo com a mesma cor (estrela cheia, voto dado). */
  filled?: boolean;
};

export function Icon({ name, size = 24, color = colors.ink, strokeWidth = 2, filled }: IconProps) {
  return (
    <Svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill={filled ? color : 'none'}
      stroke={color}
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      accessible={false}
    >
      {glyphs[name]}
    </Svg>
  );
}
