import React, { useState, useEffect } from 'react';
import { View, Text, StyleSheet, FlatList, RefreshControl } from 'react-native';
import { StatusBar } from 'expo-status-bar';

interface Endpoint {
  url: string;
  status_code: number;
  risk_score: number;
  quality_score: number;
}

export default function App() {
  const [endpoints, setEndpoints] = useState<Endpoint[]>([]);
  const [refreshing, setRefreshing] = useState(false);
  const [stats, setStats] = useState({ total: 0, gold: 0, secrets: 0 });

  const loadData = async () => {
    try {
      const response = await fetch('https://your-api.com/endpoints');
      const data = await response.json();
      setEndpoints(data.endpoints);
      setStats(data.stats);
    } catch (error) {
      console.error('Failed to load data:', error);
    }
  };

  const onRefresh = async () => {
    setRefreshing(true);
    await loadData();
    setRefreshing(false);
  };

  useEffect(() => {
    loadData();
  }, []);

  const renderItem = ({ item }: { item: Endpoint }) => (
    <View style={styles.endpointCard}>
      <Text style={styles.url} numberOfLines={1}>
        {item.url}
      </Text>
      <View style={styles.stats}>
        <Text style={styles.stat}>Status: {item.status_code}</Text>
        <Text style={[styles.stat, { color: getRiskColor(item.risk_score) }]}>
          Risk: {item.risk_score.toFixed(1)}
        </Text>
        <Text style={styles.stat}>Quality: {item.quality_score.toFixed(1)}</Text>
      </View>
    </View>
  );

  return (
    <View style={styles.container}>
      <StatusBar style="light" />
      <Text style={styles.header}>🐙 ApiKraken</Text>

      <View style={styles.summary}>
        <View style={styles.statBox}>
          <Text style={styles.statNumber}>{stats.total}</Text>
          <Text style={styles.statLabel}>Total</Text>
        </View>
        <View style={styles.statBox}>
          <Text style={styles.statNumber}>{stats.gold}</Text>
          <Text style={styles.statLabel}>Gold</Text>
        </View>
        <View style={styles.statBox}>
          <Text style={styles.statNumber}>{stats.secrets}</Text>
          <Text style={styles.statLabel}>Secrets</Text>
        </View>
      </View>

      <FlatList
        data={endpoints}
        renderItem={renderItem}
        keyExtractor={(item) => item.url}
        refreshControl={<RefreshControl refreshing={refreshing} onRefresh={onRefresh} />}
        contentContainerStyle={styles.list}
      />
    </View>
  );
}

function getRiskColor(score: number): string {
  if (score >= 7) return '#ef4444';
  if (score >= 4) return '#f59e0b';
  return '#10b981';
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#0f172a',
  },
  header: {
    fontSize: 28,
    fontWeight: 'bold',
    color: '#fff',
    padding: 20,
    paddingTop: 60,
  },
  summary: {
    flexDirection: 'row',
    justifyContent: 'space-around',
    padding: 20,
    backgroundColor: '#1e293b',
    marginHorizontal: 20,
    borderRadius: 12,
    marginBottom: 20,
  },
  statBox: {
    alignItems: 'center',
  },
  statNumber: {
    fontSize: 24,
    fontWeight: 'bold',
    color: '#0ea5e9',
  },
  statLabel: {
    fontSize: 12,
    color: '#94a3b8',
    marginTop: 4,
  },
  list: {
    padding: 20,
  },
  endpointCard: {
    backgroundColor: '#1e293b',
    padding: 16,
    borderRadius: 8,
    marginBottom: 12,
  },
  url: {
    color: '#fff',
    fontSize: 14,
    fontFamily: 'monospace',
    marginBottom: 8,
  },
  stats: {
    flexDirection: 'row',
    gap: 16,
  },
  stat: {
    color: '#94a3b8',
    fontSize: 12,
  },
});
