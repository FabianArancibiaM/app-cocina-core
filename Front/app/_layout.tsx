import { useEffect, useState } from 'react';
import { Stack, useRouter, useSegments } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useAuthStore } from '@/store/auth';

const queryClient = new QueryClient();

function AuthGate() {
  const { usuario, loadSession } = useAuthStore();
  const segments = useSegments();
  const router = useRouter();
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    loadSession().finally(() => setMounted(true));
  }, []);

  useEffect(() => {
    if (!mounted) return; // esperar a que el navigator esté listo
    const inAuth = segments[0] === '(auth)';
    if (!usuario && !inAuth) {
      router.replace('/(auth)/login');
    } else if (usuario && inAuth) {
      router.replace('/(tabs)');
    }
  }, [usuario, segments, mounted]);

  return null;
}

export default function RootLayout() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthGate />
      <StatusBar style="dark" />
      <Stack screenOptions={{ headerShown: false }}>
        <Stack.Screen name="(auth)" />
        <Stack.Screen name="(tabs)" />
        <Stack.Screen
          name="plato/[id]"
          options={{
            headerShown: true,
            title: '',
            headerBackTitle: 'Volver',
            headerBackButtonMenuEnabled: false,
          }}
        />
      </Stack>
    </QueryClientProvider>
  );
}
