"use client"

import React from "react";
import { ArrowRight, FileText, Settings, Zap } from "lucide-react";
import { motion } from "framer-motion";

export default function LandingPage() {
  const container = {
    hidden: { opacity: 0 },
    show: {
      opacity: 1,
      transition: { staggerChildren: 0.15 }
    }
  };

  const item = {
    hidden: { opacity: 0, y: 20 },
    show: { opacity: 1, y: 0, transition: { type: "spring", stiffness: 300, damping: 24 } }
  };

  return (
    <div className="flex flex-col items-center justify-center min-h-[calc(100vh-4rem)] overflow-hidden relative">
      <div className="absolute top-1/4 left-1/4 w-96 h-96 bg-primary/20 rounded-full blur-[128px] -z-10 pointer-events-none" />
      <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-blue-500/20 rounded-full blur-[128px] -z-10 pointer-events-none" />

      <motion.div 
        variants={container}
        initial="hidden"
        animate="show"
        className="container mx-auto px-4 text-center max-w-4xl"
      >
        <motion.div variants={item} className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary/10 text-primary text-sm font-medium mb-8 border border-primary/20 backdrop-blur-sm">
          <Zap className="w-4 h-4" />
          <span>V1.0 is now live — Lightning Fast Processing</span>
        </motion.div>

        <motion.h1 variants={item} className="text-5xl md:text-7xl font-extrabold tracking-tight mb-8 leading-tight">
          Cure your PDF headaches with <br className="hidden md:block" />
          <span className="text-transparent bg-clip-text bg-gradient-to-r from-primary to-blue-400">
            DoctorPDF
          </span>
        </motion.h1>

        <motion.p variants={item} className="text-xl text-muted-foreground mb-12 max-w-2xl mx-auto leading-relaxed">
          Merge, split, compress, and convert your documents securely. Built for speed with Go, Redis, and Next.js.
        </motion.p>

        <motion.div variants={item} className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-24">
          <a href="/upload" className="w-full sm:w-auto px-8 py-4 rounded-full bg-primary text-primary-foreground font-semibold text-lg hover:bg-primary/90 hover:scale-105 transition-all shadow-[0_0_40px_-10px_hsl(var(--primary))] flex items-center justify-center gap-2 group">
            Start Processing
            <ArrowRight className="w-5 h-5 group-hover:translate-x-1 transition-transform" />
          </a>
          <a href="/dashboard" className="w-full sm:w-auto px-8 py-4 rounded-full glass font-semibold text-lg hover:bg-white/10 transition-all flex items-center justify-center gap-2">
            View Dashboard
          </a>
        </motion.div>

        <motion.div variants={item} className="grid grid-cols-1 md:grid-cols-3 gap-6 text-left">
          <FeatureCard 
            icon={<FileText className="w-8 h-8 text-blue-400" />}
            title="Convert to Word"
            desc="Flawlessly convert your PDFs into editable DOCX files in seconds."
          />
          <FeatureCard 
            icon={<Settings className="w-8 h-8 text-primary" />}
            title="Advanced Tools"
            desc="Merge multiple files, split pages, and compress down to tiny sizes."
          />
          <FeatureCard 
            icon={<Zap className="w-8 h-8 text-yellow-400" />}
            title="Async Processing"
            desc="Heavy tasks run in the background. Never wait on a loading spinner."
          />
        </motion.div>
      </motion.div>
    </div>
  );
}

function FeatureCard({ icon, title, desc }: { icon: React.ReactNode, title: string, desc: string }) {
  return (
    <div className="glass-card p-6 rounded-2xl flex flex-col gap-4">
      <div className="w-14 h-14 rounded-xl bg-background/50 flex items-center justify-center border border-white/5">
        {icon}
      </div>
      <h3 className="text-xl font-bold">{title}</h3>
      <p className="text-muted-foreground leading-relaxed">{desc}</p>
    </div>
  );
}
