"use client";

import React, { useState, useRef, useEffect } from "react";
import { UploadCloud, FileType2, FileText, Settings2, Image as ImageIcon, CheckCircle2 } from "lucide-react";
import { motion, AnimatePresence } from "framer-motion";
import { toast } from "sonner";
import { useAuth } from "@/lib/auth-context";
import { AuthGuard } from "@/components/auth-guard";
import { useRouter } from "next/navigation";

export default function UploadPage() {
  const [isDragging, setIsDragging] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [progress, setProgress] = useState(0);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const { token } = useAuth();

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  };

  const handleDragLeave = () => {
    setIsDragging(false);
  };

  const uploadFile = (selectedFile: File) => {
    if (!token) return;

    if (selectedFile.size > 10 * 1024 * 1024) {
      toast.error("File is too large. Max size is 10MB.");
      return;
    }
    
    if (selectedFile.type !== "application/pdf") {
      toast.error("Invalid file type. Only PDFs are allowed.");
      return;
    }

    setFile(selectedFile);
    setProgress(0);
    
    // Real XHR Upload for actual progress tracking
    const xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/upload", true);
    xhr.setRequestHeader("Authorization", `Bearer ${token}`);

    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) {
        const percentComplete = Math.round((event.loaded / event.total) * 100);
        setProgress(percentComplete);
      }
    };

    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        toast.success(`${selectedFile.name} uploaded successfully!`);
        setProgress(100);
      } else {
        let errMsg = xhr.statusText;
        try {
          const res = JSON.parse(xhr.responseText);
          errMsg = res.error || errMsg;
        } catch(e) {}
        toast.error(`Upload failed: ${errMsg}`);
        setFile(null);
      }
    };

    xhr.onerror = () => {
      toast.error("Upload failed due to a network error.");
      setFile(null);
    };

    const formData = new FormData();
    formData.append("file", selectedFile);
    xhr.send(formData);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    
    if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
      uploadFile(e.dataTransfer.files[0]);
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files.length > 0) {
      uploadFile(e.target.files[0]);
    }
  };

  return (
    <AuthGuard>
      <div className="container mx-auto px-4 py-12 max-w-5xl">
        <motion.div 
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          className="text-center mb-12"
        >
          <h1 className="text-4xl font-bold mb-4">PDF Tools</h1>
          <p className="text-muted-foreground text-lg">Secure, lightning-fast processing right in your browser.</p>
        </motion.div>

        <div className="grid md:grid-cols-5 gap-8">
          
          {/* Upload Area */}
          <motion.div 
            className="md:col-span-3"
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ delay: 0.1 }}
          >
            <motion.div 
              className={`glass-card border-2 border-dashed rounded-3xl p-12 text-center flex flex-col items-center justify-center min-h-[400px] overflow-hidden relative
                ${isDragging ? 'border-primary bg-primary/5' : 'border-border/60'}
              `}
              animate={{ scale: isDragging ? 1.02 : 1 }}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
            >
              <input 
                type="file" 
                ref={fileInputRef} 
                className="hidden" 
                accept="application/pdf"
                onChange={handleFileChange}
              />

              <AnimatePresence mode="wait">
                {!file ? (
                  <motion.div 
                    key="upload-prompt"
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    exit={{ opacity: 0, y: -20 }}
                    className="flex flex-col items-center pointer-events-none"
                  >
                    <div className="w-24 h-24 rounded-full bg-primary/10 flex items-center justify-center mb-6">
                      <UploadCloud className="w-12 h-12 text-primary animate-pulse" />
                    </div>
                    <h3 className="text-2xl font-bold mb-2">Drag & Drop your PDF</h3>
                    <p className="text-muted-foreground mb-8">or click to browse from your computer (Max 10MB)</p>
                    <button 
                      onClick={() => fileInputRef.current?.click()} 
                      className="px-8 py-3 rounded-xl bg-primary text-primary-foreground font-semibold shadow-lg hover:shadow-primary/30 transition-all pointer-events-auto hover:-translate-y-1"
                    >
                      Select File
                    </button>
                  </motion.div>
                ) : (
                  <motion.div 
                    key="upload-progress"
                    initial={{ opacity: 0, scale: 0.9 }}
                    animate={{ opacity: 1, scale: 1 }}
                    className="w-full max-w-sm flex flex-col items-center"
                  >
                    <div className="w-16 h-16 rounded-full bg-blue-500/10 flex items-center justify-center mb-4">
                      {progress === 100 ? (
                        <CheckCircle2 className="w-8 h-8 text-green-500" />
                      ) : (
                        <FileText className="w-8 h-8 text-blue-500" />
                      )}
                    </div>
                    <h4 className="font-semibold text-lg truncate w-full mb-1">{file.name}</h4>
                    <p className="text-sm text-muted-foreground mb-6">{(file.size / 1024 / 1024).toFixed(2)} MB</p>
                    
                    <div className="w-full h-3 bg-secondary rounded-full overflow-hidden mb-2">
                      <motion.div 
                        className="h-full bg-primary"
                        initial={{ width: 0 }}
                        animate={{ width: `${progress}%` }}
                        transition={{ ease: "linear" }}
                      />
                    </div>
                    <div className="flex justify-between w-full text-xs font-medium text-muted-foreground">
                      <span>{progress < 100 ? "Uploading..." : "Complete"}</span>
                      <span>{progress}%</span>
                    </div>

                    {progress === 100 && (
                       <button 
                         onClick={() => setFile(null)} 
                         className="mt-8 px-6 py-2 rounded-lg bg-secondary text-secondary-foreground text-sm font-medium hover:bg-secondary/80 transition-colors"
                       >
                         Upload Another
                       </button>
                    )}
                  </motion.div>
                )}
              </AnimatePresence>
            </motion.div>
          </motion.div>

          {/* Tools Menu */}
          <motion.div 
            className="md:col-span-2 flex flex-col gap-4"
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: 0.2 }}
          >
            <ToolOption icon={<FileText />} title="Merge PDFs" desc="Combine multiple files into one" delay={0.1} />
            <ToolOption icon={<FileType2 />} title="Split PDF" desc="Extract pages into separate files" delay={0.2} />
            <ToolOption icon={<Settings2 />} title="Compress PDF" desc="Reduce file size drastically" delay={0.3} />
            <ToolOption icon={<FileText />} title="PDF to Word" desc="Convert to editable DOCX" delay={0.4} />
            <ToolOption icon={<ImageIcon />} title="PDF to JPG" desc="Extract pages as images" delay={0.5} />
          </motion.div>

        </div>
      </div>
    </AuthGuard>
  );
}

function ToolOption({ icon, title, desc, delay }: { icon: React.ReactNode, title: string, desc: string, delay: number }) {
  return (
    <motion.button 
      initial={{ opacity: 0, x: 20 }}
      animate={{ opacity: 1, x: 0 }}
      transition={{ delay: 0.2 + delay }}
      whileHover={{ scale: 1.02 }}
      whileTap={{ scale: 0.98 }}
      className="glass-card p-5 rounded-2xl flex items-center gap-5 group text-left"
    >
      <div className="w-12 h-12 rounded-xl bg-background/50 flex items-center justify-center text-muted-foreground group-hover:text-primary transition-colors">
        {icon}
      </div>
      <div>
        <h4 className="font-bold text-foreground group-hover:text-primary transition-colors">{title}</h4>
        <p className="text-sm text-muted-foreground">{desc}</p>
      </div>
    </motion.button>
  );
}
