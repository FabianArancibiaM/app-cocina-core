import React, { useState } from 'react';
import {
  ActivityIndicator,
  FlatList,
  Image,
  ScrollView,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useQuery } from '@tanstack/react-query';
import { Colors } from '@/constants/Colors';
import { platoApi } from '@/services/api';
import { Plato } from '@/types';
import { SearchBar } from '@/components/SearchBar';
import { TagChip } from '@/components/TagChip';
import { IngredienteChip } from '@/components/IngredienteChip';
import { EmptyState } from '@/components/EmptyState';
import { useRouter } from 'expo-router';

const TAGS_FILTRO = ['Todos', 'Vegano', 'Sin gluten', 'Rápido', 'Vegetariano'];

function ResultCard({ plato }: { plato: Plato }) {
  const router = useRouter();
  return (
    <TouchableOpacity
      style={styles.resultCard}
      onPress={() => router.push(`/plato/${plato.id}`)}
      activeOpacity={0.88}
    >
      {plato.foto_url ? (
        <Image source={{ uri: plato.foto_url }} style={styles.resultImg} />
      ) : (
        <View style={[styles.resultImg, styles.resultImgPlaceholder]}>
          <Text style={{ fontSize: 26 }}>🍽️</Text>
        </View>
      )}
      <View style={styles.resultInfo}>
        <Text style={styles.resultNombre} numberOfLines={2}>{plato.nombre}</Text>
        <Text style={styles.resultMeta}>
          ⭐ {plato.puntuacion?.promedio.toFixed(1) ?? '—'} · {plato.tiempo_minutos} min
        </Text>
      </View>
    </TouchableOpacity>
  );
}

export default function BuscarScreen() {
  const [query, setQuery] = useState('');
  const [tagActivo, setTagActivo] = useState('Todos');
  const [ingredientes, setIngredientes] = useState<string[]>([]);
  const [inputIng, setInputIng] = useState('');

  const tagsParam = tagActivo === 'Todos' ? [] : [tagActivo];

  const { data: platos = [], isLoading } = useQuery({
    queryKey: ['buscar', query, tagActivo, ingredientes],
    queryFn: () =>
      platoApi.buscar({
        q: query || undefined,
        tags: tagsParam.length ? tagsParam : undefined,
        ingredientes: ingredientes.length ? ingredientes : undefined,
      }),
    enabled: !!(query || tagsParam.length || ingredientes.length),
  });

  const agregarIngrediente = () => {
    const val = inputIng.trim().toLowerCase();
    if (val && !ingredientes.includes(val)) {
      setIngredientes((prev) => [...prev, val]);
    }
    setInputIng('');
  };

  const quitarIngrediente = (ing: string) => {
    setIngredientes((prev) => prev.filter((i) => i !== ing));
  };

  const showResults = !!(query || tagsParam.length || ingredientes.length);

  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      <View style={styles.topbar}>
        <Text style={styles.topbarTitle}>buscar</Text>
      </View>

      <ScrollView
        style={styles.scroll}
        keyboardShouldPersistTaps="handled"
        stickyHeaderIndices={[0]}
      >
        {/* Buscador — sticky */}
        <View style={styles.searchBlock}>
          <SearchBar
            value={query}
            onChangeText={setQuery}
            onClear={() => setQuery('')}
          />
          {/* Filtros de tags */}
          <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.filterRow}>
            {TAGS_FILTRO.map((t) => (
              <TagChip
                key={t}
                label={t}
                variant={tagActivo === t ? 'active' : 'outline'}
                onPress={() => setTagActivo(t)}
                small
              />
            ))}
          </ScrollView>
        </View>

        {/* Sección "¿Qué tengo en casa?" */}
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>¿QUÉ TENÉS EN CASA?</Text>
          <View style={styles.ingRow}>
            {ingredientes.map((ing) => (
              <IngredienteChip
                key={ing}
                label={`${ing}`}
                onRemove={() => quitarIngrediente(ing)}
              />
            ))}
            <TouchableOpacity style={styles.ingAdd} onPress={() => {
              // Mostrar un input inline simple
              setInputIng('');
            }}>
              <Text style={styles.ingAddText}>+ agregar</Text>
            </TouchableOpacity>
          </View>
          {/* Mini input para agregar ingredientes */}
          <SearchBar
            value={inputIng}
            onChangeText={setInputIng}
            placeholder="nombre del ingrediente..."
            onClear={() => setInputIng('')}
          />
          {inputIng.length > 0 && (
            <TouchableOpacity style={styles.addBtn} onPress={agregarIngrediente}>
              <Text style={styles.addBtnText}>Agregar "{inputIng}"</Text>
            </TouchableOpacity>
          )}
        </View>

        {/* Resultados */}
        {showResults && (
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>
              {isLoading ? 'BUSCANDO...' : `${platos.length} PLATOS ENCONTRADOS`}
            </Text>
            {isLoading ? (
              <ActivityIndicator color={Colors.brand} style={{ marginTop: 16 }} />
            ) : platos.length === 0 ? (
              <EmptyState
                emoji="🔍"
                title="Sin resultados"
                subtitle="Probá con otros ingredientes o términos."
              />
            ) : (
              <View style={styles.grid}>
                {platos.map((p) => (
                  <ResultCard key={p.id} plato={p} />
                ))}
              </View>
            )}
          </View>
        )}

        {/* Estado inicial: sin búsqueda activa */}
        {!showResults && (
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>PLATOS POPULARES</Text>
            <EmptyState
              emoji="⌕"
              title="Buscá por nombre, tag o ingrediente"
              subtitle="También podés ingresar lo que tenés en casa y te mostramos qué podés cocinar."
            />
          </View>
        )}
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: Colors.bg },
  topbar: {
    paddingHorizontal: 16,
    paddingVertical: 12,
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
    backgroundColor: Colors.surface,
  },
  topbarTitle: { fontSize: 16, fontWeight: '600', color: Colors.textPrimary },
  scroll: { flex: 1 },
  searchBlock: {
    backgroundColor: Colors.surface,
    paddingHorizontal: 14,
    paddingTop: 10,
    paddingBottom: 8,
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
    gap: 8,
  },
  filterRow: { marginTop: 4 },
  section: { padding: 14, gap: 10 },
  sectionTitle: {
    fontSize: 10,
    fontWeight: '600',
    color: Colors.textSecondary,
    letterSpacing: 0.5,
    marginBottom: 2,
  },
  ingRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 6 },
  ingAdd: {
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 20,
    borderWidth: 1,
    borderStyle: 'dashed',
    borderColor: Colors.border,
  },
  ingAddText: { fontSize: 12, color: Colors.textTertiary },
  addBtn: {
    backgroundColor: Colors.brandLight,
    borderRadius: 8,
    padding: 10,
    alignItems: 'center',
    marginTop: 4,
  },
  addBtnText: { fontSize: 13, color: Colors.brand, fontWeight: '600' },
  grid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 10,
  },
  resultCard: {
    width: '47%',
    backgroundColor: Colors.surface,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: Colors.border,
    overflow: 'hidden',
  },
  resultImg: { width: '100%', height: 80, resizeMode: 'cover' },
  resultImgPlaceholder: {
    backgroundColor: '#F0EDE5',
    alignItems: 'center',
    justifyContent: 'center',
  },
  resultInfo: { padding: 8 },
  resultNombre: { fontSize: 12, fontWeight: '600', color: Colors.textPrimary, marginBottom: 3 },
  resultMeta: { fontSize: 11, color: Colors.textSecondary },
});
