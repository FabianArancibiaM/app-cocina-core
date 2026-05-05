import React from 'react';
import { StyleSheet, Text, TouchableOpacity, View } from 'react-native';
import { Colors } from '@/constants/Colors';

type Variant = 'green' | 'blue' | 'amber' | 'outline' | 'active';

interface Props {
  label: string;
  variant?: Variant;
  onPress?: () => void;
  small?: boolean;
}

const variantStyles: Record<Variant, { bg: string; text: string; border?: string }> = {
  green:   { bg: Colors.tagGreenBg,  text: Colors.tagGreen },
  blue:    { bg: Colors.tagBlueBg,   text: Colors.tagBlue  },
  amber:   { bg: Colors.tagAmberBg,  text: Colors.tagAmber },
  outline: { bg: Colors.surface,     text: Colors.textSecondary, border: Colors.border },
  active:  { bg: Colors.brand,       text: Colors.white },
};

export function TagChip({ label, variant = 'outline', onPress, small = false }: Props) {
  const v = variantStyles[variant];
  const Container = onPress ? TouchableOpacity : View;

  return (
    <Container
      onPress={onPress}
      style={[
        styles.chip,
        { backgroundColor: v.bg, borderColor: v.border ?? 'transparent' },
        v.border ? styles.bordered : undefined,
        small ? styles.small : undefined,
      ]}
    >
      <Text style={[styles.label, { color: v.text }, small ? styles.labelSmall : undefined]}>
        {label}
      </Text>
    </Container>
  );
}

const styles = StyleSheet.create({
  chip: {
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 20,
    alignSelf: 'flex-start',
  },
  bordered: { borderWidth: 1 },
  small: { paddingHorizontal: 8, paddingVertical: 3 },
  label: { fontSize: 12, fontWeight: '500' },
  labelSmall: { fontSize: 10 },
});
