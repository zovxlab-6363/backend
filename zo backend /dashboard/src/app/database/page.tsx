'use client';

import { useState, useEffect } from 'react';
import DashboardLayout from '@/components/DashboardLayout';
import { 
  Database, 
  CheckCircle, 
  XCircle, 
  Clock, 
  HardDrive,
  Activity,
  Zap
} from 'lucide-react';

interface DatabaseHealth {
  connected: boolean;
  responseTime: number;
  lastChecked: string;
}

export default function DatabasePage() {
  const [health, setHealth] = useState<DatabaseHealth>({
    connected: false,
    responseTime: 0,
    lastChecked: ''
  });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    checkDatabaseHealth();
    const interval = setInterval(checkDatabaseHealth, 30000); // Check every 30 seconds
    return () => clearInterval(interval);
  }, []);

  const checkDatabaseHealth = async () => {
    const startTime = Date.now();
    try {
      const response = await fetch('http://localhost:8080/health');
      const endTime = Date.now();
      
      if (response.ok) {
        setHealth({
          connected: true,
          responseTime: endTime - startTime,
          lastChecked: new Date().toLocaleString()
        });
      } else {
        setHealth({
          connected: false,
          responseTime: 0,
          lastChecked: new Date().toLocaleString()
        });
      }
    } catch (error) {
      setHealth({
        connected: false,
        responseTime: 0,
        lastChecked: new Date().toLocaleString()
      });
    } finally {
      setLoading(false);
    }
  };

  return (
    <DashboardLayout>
      <div className="space-y-6">
        {/* Header */}
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Database Management</h1>
          <p className="text-gray-600 mt-2">Monitor and manage your PostgreSQL database</p>
        </div>

        {/* Database Status */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">Connection Status</p>
                <div className="flex items-center mt-2">
                  {health.connected ? (
                    <>
                      <CheckCircle className="h-5 w-5 text-green-500 mr-2" />
                      <span className="text-lg font-semibold text-green-600">Connected</span>
                    </>
                  ) : (
                    <>
                      <XCircle className="h-5 w-5 text-red-500 mr-2" />
                      <span className="text-lg font-semibold text-red-600">Disconnected</span>
                    </>
                  )}
                </div>
              </div>
              <div className={`w-12 h-12 rounded-lg flex items-center justify-center ${
                health.connected ? 'bg-green-50' : 'bg-red-50'
              }`}>
                <Database className={`h-6 w-6 ${
                  health.connected ? 'text-green-600' : 'text-red-600'
                }`} />
              </div>
            </div>
          </div>

          <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">Response Time</p>
                <p className="text-3xl font-bold text-gray-900 mt-2">
                  {health.responseTime}ms
                </p>
              </div>
              <div className="w-12 h-12 bg-blue-50 rounded-lg flex items-center justify-center">
                <Clock className="h-6 w-6 text-blue-600" />
              </div>
            </div>
          </div>

          <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-600">Last Checked</p>
                <p className="text-sm font-semibold text-gray-900 mt-2">
                  {health.lastChecked || 'Never'}
                </p>
              </div>
              <div className="w-12 h-12 bg-purple-50 rounded-lg flex items-center justify-center">
                <Activity className="h-6 w-6 text-purple-600" />
              </div>
            </div>
          </div>
        </div>

        {/* Database Information */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Database Information</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <h3 className="text-md font-medium text-gray-700 mb-3">Configuration</h3>
              <div className="space-y-2">
                <div className="flex justify-between">
                  <span className="text-sm text-gray-600">Database Type:</span>
                  <span className="text-sm font-medium">PostgreSQL</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-sm text-gray-600">Host:</span>
                  <span className="text-sm font-medium">localhost</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-sm text-gray-600">Port:</span>
                  <span className="text-sm font-medium">5432</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-sm text-gray-600">SSL Mode:</span>
                  <span className="text-sm font-medium">Disabled</span>
                </div>
              </div>
            </div>
            
            <div>
              <h3 className="text-md font-medium text-gray-700 mb-3">Tables</h3>
              <div className="space-y-2">
                <div className="flex items-center justify-between p-2 bg-gray-50 rounded">
                  <span className="text-sm font-medium">prompts</span>
                  <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
                    Active
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Quick Actions */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h2>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <button 
              onClick={checkDatabaseHealth}
              disabled={loading}
              className="flex items-center justify-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors disabled:opacity-50"
            >
              <Zap className="h-5 w-5 text-blue-600 mr-2" />
              <span className="font-medium">Test Connection</span>
            </button>
            
            <button className="flex items-center justify-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors">
              <HardDrive className="h-5 w-5 text-green-600 mr-2" />
              <span className="font-medium">View Tables</span>
            </button>
            
            <button className="flex items-center justify-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors">
              <Activity className="h-5 w-5 text-purple-600 mr-2" />
              <span className="font-medium">Performance</span>
            </button>
            
            <button className="flex items-center justify-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors">
              <Database className="h-5 w-5 text-orange-600 mr-2" />
              <span className="font-medium">Backup</span>
            </button>
          </div>
        </div>

        {/* Connection Logs */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Connection Logs</h2>
          <div className="space-y-2">
            <div className="flex items-center p-3 bg-green-50 rounded-lg">
              <CheckCircle className="h-4 w-4 text-green-500 mr-3" />
              <div className="flex-1">
                <p className="text-sm font-medium text-green-900">Database connection established</p>
                <p className="text-xs text-green-700">{health.lastChecked}</p>
              </div>
            </div>
            
            <div className="flex items-center p-3 bg-blue-50 rounded-lg">
              <Database className="h-4 w-4 text-blue-500 mr-3" />
              <div className="flex-1">
                <p className="text-sm font-medium text-blue-900">Tables created successfully</p>
                <p className="text-xs text-blue-700">Initial setup completed</p>
              </div>
            </div>
            
            <div className="flex items-center p-3 bg-gray-50 rounded-lg">
              <Activity className="h-4 w-4 text-gray-500 mr-3" />
              <div className="flex-1">
                <p className="text-sm font-medium text-gray-900">Monitoring active</p>
                <p className="text-xs text-gray-700">Health checks running every 30 seconds</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </DashboardLayout>
  );
}
