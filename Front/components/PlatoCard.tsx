import React from 'react';
import {
  Image,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useRouter } from 'expo-router';
import { Colors } from '@/constants/Colors';
import { Plato } from '@/types';
import { Avatar } from './Avatar';
import { TagChip } from './TagChip';

interface Props {
  plato: Plato;
}

function tagVariant(nombre: string): 'green' | 'blue' | 'amber' {
  const n = nombre.toLowerCase();
  if (n.includes('vegan') || n.includes('sin gluten') || n.includes('vegetar')) return 'green';
  if (n.includes('min') || n.includes('rápido') || n.includes('fácil')) return 'amber';
  return 'blue';
}

export function PlatoCard({ plato }: Props) {
  const router = useRouter();

  return (
    <TouchableOpacity
      style={styles.card}
      activeOpacity={0.92}
      onPress={() => router.push(`/plato/${plato.id}`)}
    >
      {/* Cabecera con autor */}
      <View style={styles.header}>
        {plato.autor && (
          <Avatar nombre={plato.autor.nombre} avatarUrl={plato.autor.avatar_url} size={28} />
        )}
        <View style={styles.headerText}>
          <Text style={styles.autorNombre}>{plato.autor?.nombre ?? 'Usuario'}</Text>
          <Text style={styles.tiempo}>
            {plato.tiempo_minutos} min
          </Text>
        </View>
        <Text style={styles.dots}>⋯</Text>
      </View>

      {/* Imagen */}
      {plato.foto_url ? (
        <Image source={{ uri: plato.foto_url }} style={styles.foto} />
      ) : (
        <View style={[styles.foto, styles.fotoPlaceholder]}>
          <Text style={styles.fotoEmoji}>🍽️</Text>
        </View>
      )}

      {/* Acciones */}
      <View style={styles.actions}>
        <Text style={styles.action}>♡  {plato.puntuacion?.total ?? 0}</Text>
        <Text style={styles.action}>
          ⭐  {plato.puntuacion ? plato.puntuacion.promedio.toFixed(1) : '—'}
        </Text>
      </View>

      {/* Nombre */}
      <Text style={styles.nombre} numberOfLines={1}>{plato.nombre}</Text>

      {/* Tags */}
      {plato.tags && plato.tags.length > 0 && (
        <View style={styles.tags}>
          {plato.tags.slice(0, 3).map((t) => (
            <TagChip key={t.id} label={t.nombre} variant={tagVariant(t.nombre)} small />
          ))}
        </View>
      )}
    </TouchableOpacity>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: Colors.surface,
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    paddingHorizontal: 14,
    paddingVertical: 10,
  },
  headerText: { flex: 1 },
  autorNombre: { fontSize: 13, fontWeight: '600', color: Colors.textPrimary },
  tiempo: { fontSize: 11, color: Colors.textTertiary },
  dots: { fontSize: 16, color: Colors.textTertiary },
  foto: { width: '100%', height: 220, resizeMode: 'cover' },
  fotoPlaceholder: {
    backgroundColor: '#F0EDE5',
    alignItems: 'center',
    justifyContent: 'center',
  },
  fotoEmoji: { fontSize: 52 },
  actions: {
    flexDirection: 'row',
    gap: 14,
    paddingHorizontal: 14,
    paddingTop: 8,
    paddingBottom: 4,
  },
  action: { fontSize: 13, color: Colors.textSecondary },
  nombre: {
    fontSize: 14,
    fontWeight: '600',
    color: Colors.textPrimary,
    paddingHorizontal: 14,
    paddingBottom: 6,
  },
  tags: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 5,
    paddingHorizontal: 14,
    paddingBottom: 12,
  },
});
