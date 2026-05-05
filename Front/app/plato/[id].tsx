import React from 'react';
import {
  ActivityIndicator,
  FlatList,
  Image,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useLocalSearchParams } from 'expo-router';
import { useQuery } from '@tanstack/react-query';
import { Colors } from '@/constants/Colors';
import { platoApi, comentarioApi } from '@/services/api';
import { Avatar } from '@/components/Avatar';
import { TagChip } from '@/components/TagChip';
import { IngredienteChip } from '@/components/IngredienteChip';
import { EmptyState } from '@/components/EmptyState';

export default function PlatoDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();

  const { data: plato, isLoading } = useQuery({
    queryKey: ['plato', id],
    queryFn: () => platoApi.getById(id),
    enabled: !!id,
  });

  const { data: comentariosRaw } = useQuery({
    queryKey: ['comentarios', id],
    queryFn: () => comentarioApi.list(id),
    enabled: !!id,
  });
  const comentarios = comentariosRaw ?? [];

  if (isLoading) {
    return (
      <SafeAreaView style={styles.safe}>
        <ActivityIndicator style={styles.loader} color={Colors.brand} />
      </SafeAreaView>
    );
  }

  if (!plato) {
    return (
      <SafeAreaView style={styles.safe}>
        <EmptyState emoji="❓" title="Plato no encontrado" />
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView style={styles.safe} edges={['bottom']}>
      <ScrollView>
        {/* Foto */}
        {plato.foto_url ? (
          <Image source={{ uri: plato.foto_url }} style={styles.foto} />
        ) : (
          <View style={[styles.foto, styles.fotoPlaceholder]}>
            <Text style={styles.fotoEmoji}>🍽️</Text>
          </View>
        )}

        <View style={styles.body}>
          {/* Nombre y puntuación */}
          <Text style={styles.nombre}>{plato.nombre}</Text>
          <View style={styles.metaRow}>
            <Text style={styles.meta}>⏱ {plato.tiempo_minutos} min</Text>
            {plato.puntuacion && (
              <Text style={styles.meta}>
                ⭐ {plato.puntuacion.promedio.toFixed(1)} ({plato.puntuacion.total})
              </Text>
            )}
          </View>

          {/* Tags */}
          {plato.tags && plato.tags.length > 0 && (
            <View style={styles.row}>
              {plato.tags.map((t) => (
                <TagChip key={t.id} label={t.nombre} variant="blue" small />
              ))}
            </View>
          )}

          {/* Autor */}
          {plato.autor && (
            <View style={styles.autorRow}>
              <Avatar nombre={plato.autor.nombre} avatarUrl={plato.autor.avatar_url} size={30} />
              <Text style={styles.autorNombre}>{plato.autor.nombre}</Text>
            </View>
          )}

          {/* Descripción */}
          {plato.descripcion ? (
            <Text style={styles.descripcion}>{plato.descripcion}</Text>
          ) : null}

          {/* Ingredientes */}
          {plato.ingredientes && plato.ingredientes.length > 0 && (
            <View style={styles.section}>
              <Text style={styles.sectionTitle}>INGREDIENTES</Text>
              <View style={styles.row}>
                {plato.ingredientes.map((ing) => (
                  <IngredienteChip key={ing.id} label={ing.nombre} />
                ))}
              </View>
            </View>
          )}

          {/* Preparación */}
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>PREPARACIÓN</Text>
            <Text style={styles.pasos}>{plato.pasos}</Text>
          </View>

          {/* Comentarios */}
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>
              COMENTARIOS ({comentarios.length})
            </Text>
            {comentarios.length === 0 ? (
              <Text style={styles.sinComentarios}>Sé el primero en comentar.</Text>
            ) : (
              comentarios.map((c) => (
                <View key={c.id} style={styles.comentario}>
                  {c.autor && (
                    <Avatar nombre={c.autor.nombre} size={24} />
                  )}
                  <View style={styles.comentarioBody}>
                    <Text style={styles.comentarioAutor}>{c.autor?.nombre ?? 'Usuario'}</Text>
                    <Text style={styles.comentarioTexto}>{c.texto}</Text>
                  </View>
                </View>
              ))
            )}
          </View>
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: Colors.bg },
  loader: { marginTop: 80 },
  foto: { width: '100%', height: 260, resizeMode: 'cover' },
  fotoPlaceholder: {
    backgroundColor: '#F0EDE5',
    alignItems: 'center',
    justifyContent: 'center',
  },
  fotoEmoji: { fontSize: 60 },
  body: { padding: 16, gap: 10 },
  nombre: { fontSize: 22, fontWeight: '700', color: Colors.textPrimary, letterSpacing: -0.3 },
  metaRow: { flexDirection: 'row', gap: 14 },
  meta: { fontSize: 13, color: Colors.textSecondary },
  row: { flexDirection: 'row', flexWrap: 'wrap', gap: 6 },
  autorRow: { flexDirection: 'row', alignItems: 'center', gap: 8, marginTop: 4 },
  autorNombre: { fontSize: 13, fontWeight: '600', color: Colors.textPrimary },
  descripcion: { fontSize: 14, color: Colors.textSecondary, lineHeight: 20 },
  section: { gap: 8, marginTop: 8 },
  sectionTitle: {
    fontSize: 10, fontWeight: '600',
    color: Colors.textSecondary, letterSpacing: 0.5,
  },
  pasos: { fontSize: 14, color: Colors.textPrimary, lineHeight: 22 },
  sinComentarios: { fontSize: 13, color: Colors.textTertiary },
  comentario: { flexDirection: 'row', gap: 10, alignItems: 'flex-start' },
  comentarioBody: { flex: 1 },
  comentarioAutor: { fontSize: 12, fontWeight: '600', color: Colors.textPrimary },
  comentarioTexto: { fontSize: 13, color: Colors.textSecondary, lineHeight: 18 },
});
