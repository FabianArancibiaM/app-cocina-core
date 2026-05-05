import React from 'react';
import {
  ScrollView,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { Colors } from '@/constants/Colors';
import { useAuthStore } from '@/store/auth';
import { Avatar } from '@/components/Avatar';

const EMOJI_GRID = ['🥗','🍝','🥘','🫔','🥚','🍲','🥙','🍜','🥗'];

export default function PerfilScreen() {
  const { usuario, logout } = useAuthStore();

  if (!usuario) return null;

  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      <View style={styles.topbar}>
        <Text style={styles.topbarTitle}>{usuario.nombre}</Text>
        <TouchableOpacity onPress={logout}>
          <Text style={styles.logoutText}>salir</Text>
        </TouchableOpacity>
      </View>

      <ScrollView>
        <View style={styles.profileHeader}>
          <View style={styles.profileTop}>
            <Avatar nombre={usuario.nombre} avatarUrl={usuario.avatar_url} size={56} />
            <View style={styles.stats}>
              {[['0','platos'],['0','seguidores'],['0','siguiendo']].map(([n, l]) => (
                <View key={l} style={styles.stat}>
                  <Text style={styles.statNum}>{n}</Text>
                  <Text style={styles.statLabel}>{l}</Text>
                </View>
              ))}
            </View>
          </View>
          <Text style={styles.nombre}>{usuario.nombre}</Text>
          {usuario.bio && <Text style={styles.bio}>{usuario.bio}</Text>}
          <TouchableOpacity style={styles.editBtn}>
            <Text style={styles.editBtnText}>Editar perfil</Text>
          </TouchableOpacity>
        </View>

        {/* Grid de platos */}
        <View style={styles.grid}>
          {EMOJI_GRID.map((e, i) => (
            <View key={i} style={styles.gridCell}>
              <Text style={styles.gridEmoji}>{e}</Text>
            </View>
          ))}
        </View>
      </ScrollView>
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
    paddingVertical: 12,
    borderBottomWidth: 1,
    borderBottomColor: Colors.border,
    backgroundColor: Colors.surface,
  },
  topbarTitle: { fontSize: 16, fontWeight: '600', color: Colors.textPrimary },
  logoutText: { fontSize: 13, color: Colors.textSecondary },
  profileHeader: { padding: 14, backgroundColor: Colors.surface },
  profileTop: { flexDirection: 'row', alignItems: 'center', gap: 16, marginBottom: 10 },
  stats: { flex: 1, flexDirection: 'row', justifyContent: 'space-around' },
  stat: { alignItems: 'center', gap: 2 },
  statNum: { fontSize: 16, fontWeight: '700', color: Colors.textPrimary },
  statLabel: { fontSize: 10, color: Colors.textSecondary },
  nombre: { fontSize: 14, fontWeight: '700', color: Colors.textPrimary, marginBottom: 2 },
  bio: { fontSize: 12, color: Colors.textSecondary, marginBottom: 10, lineHeight: 17 },
  editBtn: {
    borderWidth: 1.5,
    borderColor: Colors.border,
    borderRadius: 8,
    paddingVertical: 7,
    alignItems: 'center',
  },
  editBtnText: { fontSize: 13, fontWeight: '600', color: Colors.textPrimary },
  grid: { flexDirection: 'row', flexWrap: 'wrap' },
  gridCell: {
    width: '33.33%',
    aspectRatio: 1,
    backgroundColor: '#F0EDE5',
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 0.75,
    borderColor: Colors.surface,
  },
  gridEmoji: { fontSize: 28 },
});
