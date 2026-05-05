import React from 'react';
import { StyleSheet, Text, TouchableOpacity } from 'react-native';
import { Colors } from '@/constants/Colors';

interface Props {
  label: string;
  onRemove?: () => void;
}

export function IngredienteChip({ label, onRemove }: Props) {
  return (
    <TouchableOpacity style={styles.chip} onPress={onRemove} activeOpacity={onRemove ? 0.7 : 1}>
      <Text style={styles.label}>{label}</Text>
      {onRemove && <Text style={styles.remove}> ×</Text>}
    </TouchableOpacity>
  );
}

const styles = StyleSheet.create({
  chip: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: Colors.tagBlueBg,
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 20,
  },
  label: { fontSize: 12, fontWeight: '500', color: Colors.tagBlue },
  remove: { fontSize: 14, color: Colors.tagBlue, marginLeft: 2 },
});
