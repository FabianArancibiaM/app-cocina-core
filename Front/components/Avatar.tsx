import React from 'react';
import { Image, StyleSheet, Text, View } from 'react-native';
import { Colors } from '@/constants/Colors';

const PALETTE = [Colors.brand, Colors.green, Colors.blue, Colors.purple];

function colorForName(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i++) hash = name.charCodeAt(i) + ((hash << 5) - hash);
  return PALETTE[Math.abs(hash) % PALETTE.length];
}

function initials(name: string): string {
  return name
    .split(' ')
    .slice(0, 2)
    .map((w) => w[0])
    .join('')
    .toUpperCase();
}

interface Props {
  nombre: string;
  avatarUrl?: string;
  size?: number;
  withRing?: boolean;
}

export function Avatar({ nombre, avatarUrl, size = 36, withRing = false }: Props) {
  const bg = colorForName(nombre);

  const inner = avatarUrl ? (
    <Image source={{ uri: avatarUrl }} style={[styles.img, { width: size, height: size, borderRadius: size / 2 }]} />
  ) : (
    <View style={[styles.fallback, { width: size, height: size, borderRadius: size / 2, backgroundColor: bg }]}>
      <Text style={[styles.initials, { fontSize: size * 0.36 }]}>{initials(nombre)}</Text>
    </View>
  );

  if (withRing) {
    return (
      <View style={[styles.ring, { width: size + 6, height: size + 6, borderRadius: (size + 6) / 2 }]}>
        {inner}
      </View>
    );
  }
  return inner;
}

const styles = StyleSheet.create({
  ring: {
    borderWidth: 2,
    borderColor: Colors.brand,
    padding: 2,
    alignItems: 'center',
    justifyContent: 'center',
  },
  fallback: {
    alignItems: 'center',
    justifyContent: 'center',
  },
  initials: { color: Colors.white, fontWeight: '600' },
  img: { resizeMode: 'cover' },
});
