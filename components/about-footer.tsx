"use client";

import React from "react";
import { Zap, ShieldCheck, Target, BrainCircuit } from "lucide-react";
import Link from "next/link";

export function AboutFooter() {
  return (
    <footer className="relative mt-20 border-t border-border/40 bg-gradient-to-b from-background to-background/50 overflow-hidden">
      {/* Subtle top gradient line (Vercel style) */}
      <div className="absolute top-0 left-1/2 -translate-x-1/2 w-full max-w-3xl h-[1px] bg-gradient-to-r from-transparent via-primary/30 to-transparent" />
      <div className="absolute bottom-0 right-0 w-[500px] h-[500px] bg-primary/5 rounded-full blur-[128px] -z-10 pointer-events-none" />

      <div className="container mx-auto px-6 py-16 md:py-24">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-16 lg:gap-8 items-start">
          
          {/* About Section */}
          <div className="flex flex-col gap-6 max-w-xl">
            <div>
              <h2 className="text-3xl font-bold tracking-tight mb-3 text-foreground">About Doctor PDF</h2>
              <p className="text-lg text-primary font-medium">Your PDF’s best doctor — fast, secure, intelligent.</p>
            </div>
            <div className="space-y-4 text-muted-foreground leading-relaxed">
              <p>
                Doctor PDF is a modern, high-performance platform designed to simplify how users interact with documents. Built for speed, reliability, and scalability, it enables seamless PDF operations including editing, merging, compressing, and converting files — all within a clean, intuitive interface.
              </p>
              <p>
                Our mission is to deliver a frictionless experience that enhances productivity and provides meaningful insights from documents for students, professionals, and researchers.
              </p>
            </div>
          </div>

          {/* Highlights & Branding */}
          <div className="flex flex-col gap-8 lg:ml-auto w-full max-w-md">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <HighlightItem icon={<Zap className="w-5 h-5 text-yellow-500" />} text="Lightning-fast processing" />
              <HighlightItem icon={<ShieldCheck className="w-5 h-5 text-green-500" />} text="Secure file handling" />
              <HighlightItem icon={<Target className="w-5 h-5 text-blue-500" />} text="Precision-focused tools" />
              <HighlightItem icon={<BrainCircuit className="w-5 h-5 text-purple-500" />} text="Intelligent workflows" />
            </div>
            <div className="pt-6 border-t border-border/40 flex items-center gap-4">
               <span className="text-sm font-medium text-muted-foreground">Branding</span>
               <div className="px-4 py-1.5 rounded-full bg-secondary/30 border border-border/50 text-xs font-semibold text-foreground flex items-center gap-2 shadow-sm">
                 <span className="w-2 h-2 rounded-full bg-primary animate-pulse" />
                 Powered by xdragon
               </div>
            </div>
          </div>
        </div>
      </div>

      {/* Bottom Footer Area */}
      <div className="border-t border-border/40 bg-background/50 backdrop-blur-md">
        <div className="container mx-auto px-6 py-6 flex flex-col md:flex-row items-center justify-between gap-6">
          <div className="flex items-center gap-2 text-sm text-muted-foreground">
            <span className="font-semibold text-foreground">© 2026 Doctor PDF.</span> 
            <span>All rights reserved.</span>
          </div>
          
          <div className="flex flex-wrap items-center justify-center gap-x-8 gap-y-4 text-sm text-muted-foreground font-medium">
            <Link href="#" className="hover:text-foreground transition-colors duration-200">Privacy Policy</Link>
            <Link href="#" className="hover:text-foreground transition-colors duration-200">Terms of Service</Link>
            <span className="hidden md:inline-block w-1 h-1 rounded-full bg-border" />
            <span className="hover:text-foreground transition-colors duration-200 cursor-default">Powered by xdragon</span>
          </div>
        </div>
      </div>
    </footer>
  );
}

function HighlightItem({ icon, text }: { icon: React.ReactNode; text: string }) {
  return (
    <div className="flex items-center gap-3 p-3 rounded-2xl bg-secondary/10 border border-border/30 hover:bg-secondary/30 hover:border-border/50 transition-all duration-300 group cursor-default shadow-sm">
      <div className="w-10 h-10 rounded-xl bg-background flex items-center justify-center border border-border/50 group-hover:scale-105 transition-transform duration-300 shadow-sm">
        {icon}
      </div>
      <span className="text-sm font-medium text-foreground leading-tight">{text}</span>
    </div>
  );
}
