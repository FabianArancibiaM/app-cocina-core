import React, { useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  Image,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import * as ImagePicker from 'expo-image-picker';
import { useRouter } from 'expo-router';
import { Colors } from '@/constants/Colors';
import { platoApi } from '@/services/api';
import { IngredienteChip } from '@/components/IngredienteChip';

export default function CrearScreen() {
  const router = useRouter();

  const [nombre, setNombre] = useState('');
  const [descripcion, setDescripcion] = useState('');
  const [pasos, setPasos] = useState('');
  const [tiempoMin, setTiempoMin] = useState('');
  const [ingredientes, setIngredientes] = useState<string[]>([]);
  const [inputIng, setInputIng] = useState('');
  const [fotoUri, setFotoUri] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const pickImage = async () => {
    const { status } = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (status !== 'granted') {
      Alert.alert('Permiso requerido', 'Necesitamos acceso a tus fotos.');
      return;
    }
    const result = await ImagePicker.launchImageLibraryAsync({
      mediaTypes: ImagePicker.MediaTypeOptions.Images,
      allowsEditing: true,
      aspect: [4, 3],
      quality: 0.8,
    });
    if (!result.canceled) setFotoUri(result.assets[0].uri);
  };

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

  const handlePublicar = async () => {
    if (!nombre.trim()) return Alert.alert('Falta el nombre del plato');
    if (ingredientes.length === 0) return Alert.alert('Agregá al menos un ingrediente');
    if (!pasos.trim()) return Alert.alert('Falta la preparación');
    if (!tiempoMin || isNaN(Number(tiempoMin))) return Alert.alert('Ingresá el tiempo en minutos');

    setIsSubmitting(true);
    try {
      const plato = await platoApi.create({
        nombre: nombre.trim(),
        descripcion: descripcion.trim() || undefined,
        tiempo_minutos: Number(tiempoMin),
        pasos: pasos.trim(),
        ingredientes,
        // foto_url: En producción, subir primero a Cloudinary y usar la URL
      });
      Alert.alert('¡Publicado!', `"${plato.nombre}" ya está en el feed.`, [
        { text: 'Ver', onPress: () => router.push(`/plato/${plato.id}`) },
        { text: 'OK', onPress: () => router.replace('/(tabs)') },
      ]);
    } catch (e: any) {
      Alert.alert('Error', e?.response?.data?.error ?? 'No se pudo publicar el plato.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <SafeAreaView style={styles.safe} edges={['top']}>
      {/* Header */}
      <View style={styles.topbar}>
        <Text style={styles.topbarTitle}>nuevo plato</Text>
        <TouchableOpacity
          onPress={handlePublicar}
          disabled={isSubmitting}
          activeOpacity={0.75}
        >
          {isSubmitting ? (
            <ActivityIndicator color={Colors.brand} />
          ) : (
            <Text style={styles.publishBtn}>publicar</Text>
          )}
        </TouchableOpacity>
      </View>

      <KeyboardAvoidingView
        style={styles.flex}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        keyboardVerticalOffset={90}
      >
        <ScrollView
          style={styles.scroll}
          contentContainerStyle={styles.scrollContent}
          keyboardShouldPersistTaps="handled"
        >
          {/* Foto */}
          <TouchableOpacity style={styles.photoDrop} onPress={pickImage} activeOpacity={0.8}>
            {fotoUri ? (
              <Image source={{ uri: fotoUri }} style={styles.photoPreview} />
            ) : (
              <>
                <Text style={styles.photoIcon}>📷</Text>
                <Text style={styles.photoText}>agregar foto del plato</Text>
              </>
            )}
          </TouchableOpacity>

          {/* Nombre */}
          <Text style={styles.label}>Nombre del plato *</Text>
          <TextInput
            style={styles.input}
            value={nombre}
            onChangeText={setNombre}
            placeholder="Ej: Tortilla española clásica"
            placeholderTextColor={Colors.textTertiary}
          />

          {/* Descripción */}
          <Text style={styles.label}>Descripción (opcional)</Text>
          <TextInput
            style={styles.input}
            value={descripcion}
            onChangeText={setDescripcion}
            placeholder="Una frase sobre este plato..."
            placeholderTextColor={Colors.textTertiary}
            multiline
          />

          {/* Tiempo */}
          <Text style={styles.label}>Tiempo de preparación (minutos) *</Text>
          <TextInput
            style={styles.input}
            value={tiempoMin}
            onChangeText={setTiempoMin}
            placeholder="Ej: 25"
            placeholderTextColor={Colors.textTertiary}
            keyboardType="number-pad"
          />

          {/* Ingredientes */}
          <Text style={styles.label}>Ingredientes *</Text>
          <View style={styles.ingRow}>
            {ingredientes.map((ing) => (
              <IngredienteChip key={ing} label={ing} onRemove={() => quitarIngrediente(ing)} />
            ))}
          </View>
          <View style={styles.ingInputRow}>
            <TextInput
              style={[styles.input, styles.ingInput]}
              value={inputIng}
              onChangeText={setInputIng}
              placeholder="nombre del ingrediente"
              placeholderTextColor={Colors.textTertiary}
              onSubmitEditing={agregarIngrediente}
              returnKeyType="done"
            />
            <TouchableOpacity style={styles.ingAddBtn} onPress={agregarIngrediente}>
              <Text style={styles.ingAddBtnText}>+</Text>
            </TouchableOpacity>
          </View>

          {/* Badge IA (aparece cuando hay ingredientes) */}
          {ingredientes.length > 0 && (
            <View style={styles.aiBadge}>
              <Text style={styles.aiIcon}>✦</Text>
              <Text style={styles.aiText}>
                Claude detectará automáticamente los tags (vegano, sin gluten, tiempo...) al publicar.
              </Text>
            </View>
          )}

          {/* Preparación */}
          <Text style={styles.label}>Preparación *</Text>
          <TextInput
            style={[styles.input, styles.pasos]}
            value={pasos}
            onChangeText={setPasos}
            placeholder="Describí los pasos uno a uno..."
            placeholderTextColor={Colors.textTertiary}
            multiline
            textAlignVertical="top"
          />

          {/* Botón final */}
          <TouchableOpacity
            style={[styles.submitBtn, isSubmitting && styles.submitBtnDisabled]}
            onPress={handlePublicar}
            disabled={isSubmitting}
            activeOpacity={0.85}
          >
            {isSubmitting ? (
              <ActivityIndicator color={Colors.white} />
            ) : (
              <Text style={styles.submitBtnText}>Publicar plato</Text>
            )}
          </TouchableOpacity>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: Colors.bg },
  flex: { flex: 1 },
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
  publishBtn: { fontSize: 14, fontWeight: '600', color: Colors.brand },
  scroll: { flex: 1 },
  scrollContent: { padding: 16, gap: 6, paddingBottom: 40 },
  photoDrop: {
    height: 120,
    borderRadius: 12,
    borderWidth: 1.5,
    borderStyle: 'dashed',
    borderColor: Colors.border,
    backgroundColor: Colors.bg,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 12,
    overflow: 'hidden',
    gap: 6,
  },
  photoPreview: { width: '100%', height: '100%', resizeMode: 'cover' },
  photoIcon: { fontSize: 28 },
  photoText: { fontSize: 13, color: Colors.textTertiary },
  label: {
    fontSize: 12,
    fontWeight: '500',
    color: Colors.textSecondary,
    marginTop: 10,
    marginBottom: 4,
  },
  input: {
    backgroundColor: Colors.surface,
    borderWidth: 1,
    borderColor: Colors.border,
    borderRadius: 10,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 14,
    color: Colors.textPrimary,
  },
  ingRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 6, marginBottom: 6 },
  ingInputRow: { flexDirection: 'row', gap: 8 },
  ingInput: { flex: 1 },
  ingAddBtn: {
    backgroundColor: Colors.brand,
    borderRadius: 10,
    paddingHorizontal: 16,
    alignItems: 'center',
    justifyContent: 'center',
  },
  ingAddBtnText: { color: Colors.white, fontSize: 20, fontWeight: '400' },
  aiBadge: {
    flexDirection: 'row',
    gap: 8,
    backgroundColor: Colors.brandLight,
    borderRadius: 10,
    padding: 10,
    marginTop: 6,
    alignItems: 'flex-start',
  },
  aiIcon: { fontSize: 14, color: Colors.tagAmber, marginTop: 1 },
  aiText: { flex: 1, fontSize: 12, color: Colors.tagAmber, lineHeight: 17 },
  pasos: { height: 100, paddingTop: 10 },
  submitBtn: {
    backgroundColor: Colors.brand,
    borderRadius: 12,
    padding: 15,
    alignItems: 'center',
    marginTop: 20,
  },
  submitBtnDisabled: { opacity: 0.7 },
  submitBtnText: { color: Colors.white, fontWeight: '600', fontSize: 16 },
});
