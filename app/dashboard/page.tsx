"use client";

import React from "react";
import { HardDrive, Clock, FileDown, Trash2, Loader2, FileText } from "lucide-react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "@/lib/auth-context";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { motion } from "framer-motion";
import { AuthGuard } from "@/components/auth-guard";
import { apiFetch } from "@/lib/api";

interface FileItem {
  id: string;
  name: string;
  type: string;
  size: number;
  created_at: string;
}

export default function DashboardPage() {
  const { token, logout } = useAuth();
  const queryClient = useQueryClient();

  const { data, isLoading, error } = useQuery({
    queryKey: ["files"],
    queryFn: async () => {
      const res = await apiFetch("/api/files");
      return res.json() as Promise<{ files: FileItem[], cached: boolean }>;
    },
  });

  const deleteMutation = useMutation({
    mutationFn: async (id: string) => {
      await apiFetch(`/api/file/${id}`, {
        method: "DELETE",
      });
    },
    onSuccess: () => {
      toast.success("File deleted");
      queryClient.invalidateQueries({ queryKey: ["files"] });
    },
    onError: () => {
      toast.error("Failed to delete file");
    }
  });

  const files = data?.files || [];
  const totalSize = files.reduce((acc, f) => acc + f.size, 0);

  return (
    <AuthGuard>
      <div className="container mx-auto px-4 py-12 max-w-6xl animate-in fade-in duration-700">
        <div className="flex items-center justify-between mb-12">
          <div>
            <h1 className="text-4xl font-bold mb-2">Dashboard</h1>
            <p className="text-muted-foreground">Manage your documents and view processing history.</p>
          </div>
          <div className="flex gap-4">
            <button onClick={logout} className="px-6 py-3 rounded-xl border border-border bg-background/50 hover:bg-muted transition-colors font-semibold text-muted-foreground">
              Log Out
            </button>
            <a href="/upload" className="px-6 py-3 rounded-xl bg-primary text-primary-foreground font-semibold hover:bg-primary/90 hover-lift transition-all shadow-lg">
              Upload New File
            </a>
          </div>
        </div>

        {/* Stats row */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
          <StatCard title="Total Files" value={files.length.toString()} icon={<HardDrive className="w-6 h-6 text-primary" />} />
          <StatCard title="Storage Used" value={`${(totalSize / 1024 / 1024).toFixed(2)} MB`} icon={<HardDrive className="w-6 h-6 text-blue-400" />} />
          <StatCard title="Processed Files" value={files.filter(f => f.type === "processed").length.toString()} icon={<Clock className="w-6 h-6 text-green-400" />} />
        </div>

        {/* File List */}
        <div className="glass-card rounded-2xl overflow-hidden">
          <div className="p-6 border-b border-border/50 flex justify-between items-center">
            <h2 className="text-xl font-semibold">Recent Files</h2>
            {data?.cached && <span className="text-xs bg-primary/10 text-primary px-2 py-1 rounded-full font-semibold">Cached in Redis ⚡</span>}
          </div>
          <div className="p-0 overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="bg-muted/50 text-muted-foreground font-medium uppercase text-xs">
                <tr>
                  <th className="px-6 py-4 rounded-tl-xl">File Name</th>
                  <th className="px-6 py-4">Status</th>
                  <th className="px-6 py-4">Size</th>
                  <th className="px-6 py-4">Date</th>
                  <th className="px-6 py-4 text-right rounded-tr-xl">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/50">
                {isLoading ? (
                  <tr>
                    <td colSpan={5} className="py-12 text-center">
                      <Loader2 className="w-8 h-8 animate-spin mx-auto text-primary" />
                    </td>
                  </tr>
                ) : files.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="py-12 text-center text-muted-foreground">
                      No files found. Upload your first PDF to get started!
                    </td>
                  </tr>
                ) : (
                  files.map((file, i) => (
                    <motion.tr 
                      key={file.id}
                      initial={{ opacity: 0, y: 10 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ delay: i * 0.05 }}
                      className="hover:bg-muted/20 transition-colors group"
                    >
                      <td className="px-6 py-4 font-medium flex items-center gap-3">
                        <div className="w-8 h-8 rounded bg-primary/10 text-primary flex items-center justify-center">
                          <FileText className="w-4 h-4" />
                        </div>
                        <span className="truncate max-w-[200px] md:max-w-xs">{file.name}</span>
                      </td>
                      <td className="px-6 py-4">
                        <span className={`px-2.5 py-1 rounded-full text-xs font-semibold ${file.type === "processed" ? 'bg-green-500/10 text-green-400 border border-green-500/20' : 'bg-blue-500/10 text-blue-400 border border-blue-500/20'}`}>
                          {file.type}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-muted-foreground">{(file.size / 1024 / 1024).toFixed(2)} MB</td>
                      <td className="px-6 py-4 text-muted-foreground">{new Date(file.created_at).toLocaleDateString()}</td>
                      <td className="px-6 py-4 text-right opacity-0 group-hover:opacity-100 transition-opacity">
                        <div className="flex items-center justify-end gap-2">
                          <a 
                            href={`http://localhost:8080/api/file/${file.id}/download?token=${token}`}
                            target="_blank" rel="noreferrer"
                            className="p-2 text-muted-foreground hover:text-white bg-background rounded hover:bg-primary/20 transition-colors inline-flex"
                          >
                            <FileDown className="w-4 h-4" />
                          </a>
                          <button 
                            onClick={() => deleteMutation.mutate(file.id)}
                            disabled={deleteMutation.isPending}
                            className="p-2 text-muted-foreground hover:text-red-400 bg-background rounded hover:bg-red-500/10 transition-colors disabled:opacity-50"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                      </td>
                    </motion.tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </AuthGuard>
  );
}

function StatCard({ title, value, icon }: { title: string, value: string, icon: React.ReactNode }) {
  return (
    <div className="glass-card p-6 rounded-2xl flex items-center gap-6">
      <div className="w-16 h-16 rounded-full bg-background/50 flex items-center justify-center border border-white/5">
        {icon}
      </div>
      <div>
        <p className="text-muted-foreground font-medium mb-1">{title}</p>
        <p className="text-3xl font-bold">{value}</p>
      </div>
    </div>
  );
}
