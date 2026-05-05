import { Tabs } from 'expo-router';
import { Colors } from '@/constants/Colors';
import { Text } from 'react-native';

function TabIcon({ icon, focused }: { icon: string; focused: boolean }) {
  return (
    <Text style={{ fontSize: 20, opacity: focused ? 1 : 0.45 }}>{icon}</Text>
  );
}

export default function TabsLayout() {
  return (
    <Tabs
      screenOptions={{
        headerShown: false,
        tabBarStyle: {
          backgroundColor: Colors.surface,
          borderTopColor: Colors.border,
          borderTopWidth: 1,
          height: 58,
          paddingBottom: 6,
        },
        tabBarActiveTintColor: Colors.brand,
        tabBarInactiveTintColor: Colors.textTertiary,
        tabBarLabelStyle: { fontSize: 10, fontWeight: '500' },
      }}
    >
      <Tabs.Screen
        name="index"
        options={{
          title: 'inicio',
          tabBarIcon: ({ focused }) => <TabIcon icon="⊞" focused={focused} />,
        }}
      />
      <Tabs.Screen
        name="buscar"
        options={{
          title: 'buscar',
          tabBarIcon: ({ focused }) => <TabIcon icon="⌕" focused={focused} />,
        }}
      />
      <Tabs.Screen
        name="crear"
        options={{
          title: 'crear',
          tabBarIcon: ({ focused }) => <TabIcon icon="⊕" focused={focused} />,
        }}
      />
      <Tabs.Screen
        name="guardados"
        options={{
          title: 'guardados',
          tabBarIcon: ({ focused }) => <TabIcon icon="♡" focused={focused} />,
        }}
      />
      <Tabs.Screen
        name="perfil"
        options={{
          title: 'perfil',
          tabBarIcon: ({ focused }) => <TabIcon icon="○" focused={focused} />,
        }}
      />
    </Tabs>
  );
}
