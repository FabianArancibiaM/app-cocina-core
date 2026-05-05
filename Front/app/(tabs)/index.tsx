import React, { useCallback, useState } from 'react';
import {
  ActivityIndicator,
  FlatList,
  RefreshControl,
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
import { PlatoCard } from '@/components/PlatoCard';
import { Avatar } from '@/components/Avatar';
import { EmptyState } from '@/components/EmptyState';
import { useAuthStore } from '@/store/auth';

const STORIES_MOCK = [
  { id: '1', nombre: 'María R.',  color: Colors.green  },
  { id: '2', nombre: 'Juan P.',   color: Colors.blue   },
  { id: '3', nombre: 'Carla M.',  color: Colors.purple },
  { id: '4', nombre: 'Diego S.',  color: Colors.brand  },
];

export default function FeedScreen() {
  const { usuario } = useAuthStore();
  const [page, setPage] = useState(1);
  const [allPlatos, setAllPlatos] = useState<Plato[]>([]);
  const [hasMore, setHasMore] = useState(true);

  const { isLoading, refetch, isFetching, data } = useQuery({
    queryKey: ['feed', page],
    queryFn: () => platoApi.feed(page, 10),
  });

  React.useEffect(() => {
    if (!data) return;
    if (data.length === 0) {
      setHasMore(false); // no hay más páginas, cortar el loop
      return;
    }
    if (page === 1) setAllPlatos(data);
    else setAllPlatos((prev) => [...prev, ...data]);
  }, [data, page]);

  const onRefresh = useCallback(async () => {
    setPage(1);
    setHasMore(true);
    await refetch();
  }, []);

  const onEndReached = () => {
    if (!isFetching && hasMore) setPage((p) => p + 1);
  };

  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      {/* Header */}
      <View style={styles.topbar}>
        <Text style={styles.logo}>platillo</Text>
        <View style={styles.icons}>
          <TouchableOpacity style={styles.iconBtn}>
            <Text style={styles.iconText}>♡</Text>
          </TouchableOpacity>
          <TouchableOpacity style={styles.iconBtn}>
            <Text style={styles.iconText}>✉</Text>
          </TouchableOpacity>
        </View>
      </View>

      {isLoading && allPlatos.length === 0 ? (
        <ActivityIndicator style={styles.loader} color={Colors.brand} />
      ) : (
        <FlatList
          data={allPlatos}
          keyExtractor={(p) => p.id}
          renderItem={({ item }) => <PlatoCard plato={item} />}
          ListHeaderComponent={
            /* Stories */
            <ScrollView
              horizontal
              showsHorizontalScrollIndicator={false}
              style={styles.stories}
              contentContainerStyle={styles.storiesContent}
            >
              {/* Story propia */}
              {usuario && (
                <View style={styles.story}>
                  <Avatar nombre={usuario.nombre} avatarUrl={usuario.avatar_url} size={44} withRing />
                  <Text style={styles.storyName} numberOfLines={1}>tu historia</Text>
                </View>
              )}
              {STORIES_MOCK.map((s) => (
                <View key={s.id} style={styles.story}>
                  <Avatar nombre={s.nombre} size={44} withRing />
                  <Text style={styles.storyName} numberOfLines={1}>{s.nombre.split(' ')[0]}</Text>
                </View>
              ))}
            </ScrollView>
          }
          ListEmptyComponent={
            <EmptyState
              emoji="🍽️"
              title="Aún no hay platos"
              subtitle="Seguí a otros cocineros o publicá el tuyo primero."
            />
          }
          refreshControl={
            <RefreshControl
              refreshing={isFetching && page === 1}
              onRefresh={onRefresh}
              tintColor={Colors.brand}
            />
          }
          onEndReached={onEndReached}
          onEndReachedThreshold={0.4}
          ListFooterComponent={
            isFetching && page > 1 ? (
              <ActivityIndicator style={{ padding: 16 }} color={Colors.brand} />
            ) : null
          }
        />
      )}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: Colors.bg },
  topbar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 16,
    paddingVertical: 10,
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
    backgroundColor: Colors.surface,
  },
  logo: { fontSize: 22, fontWeight: '700', color: Colors.brand, letterSpacing: -0.4 },
  icons: { flexDirection: 'row', gap: 6 },
  iconBtn: {
    width: 32, height: 32,
    borderRadius: 16,
    backgroundColor: Colors.bg,
    alignItems: 'center',
    justifyContent: 'center',
  },
  iconText: { fontSize: 15 },
  loader: { marginTop: 60 },
  stories: {
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
    backgroundColor: Colors.surface,
  },
  storiesContent: { paddingHorizontal: 14, paddingVertical: 10, gap: 12 },
  story: { alignItems: 'center', gap: 4, width: 56 },
  storyName: { fontSize: 10, color: Colors.textSecondary, textAlign: 'center' },
});
