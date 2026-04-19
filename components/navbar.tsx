"use client";

import React, { useState } from "react";
import Link from "next/link";
import { Menu, X } from "lucide-react";
import { ThemeToggle } from "./theme-toggle";
import { AnimatePresence, motion } from "framer-motion";

export function Navbar() {
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);

  return (
    <>
      <nav className="fixed top-0 left-0 right-0 z-50 glass border-b border-border/40 bg-background/60 backdrop-blur-md">
        <div className="container mx-auto px-4 md:px-6 h-16 flex items-center justify-between">
          {/* Logo (Always visible) */}
          <Link href="/" className="flex items-center gap-2 z-50">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-primary to-blue-500 flex items-center justify-center text-white font-bold text-xl shadow-sm">
              +
            </div>
            <span className="font-bold text-xl tracking-tight bg-clip-text text-transparent bg-gradient-to-r from-primary to-blue-400">
              DoctorPDF
            </span>
          </Link>

          {/* Desktop Navigation (Hidden on mobile) */}
          <div className="hidden md:flex items-center gap-6 text-sm font-medium text-muted-foreground">
            <Link href="/" className="hover:text-primary transition-colors">Home</Link>
            <Link href="/upload" className="hover:text-primary transition-colors">Tools</Link>
            <Link href="/dashboard" className="hover:text-primary transition-colors">Dashboard</Link>
            <ThemeToggle />
            <button className="px-4 py-2 rounded-full bg-primary/10 text-primary hover:bg-primary hover:text-white transition-all duration-300 hover-lift">
              Get Started
            </button>
          </div>

          {/* Mobile Controls (Hidden on desktop) */}
          <div className="flex items-center gap-3 md:hidden z-50">
            <ThemeToggle />
            <button 
              onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
              className="p-2 -mr-2 text-muted-foreground hover:text-foreground transition-colors"
              aria-label="Toggle mobile menu"
            >
              {isMobileMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
            </button>
          </div>
        </div>
      </nav>

      {/* Mobile Menu Dropdown */}
      <AnimatePresence>
        {isMobileMenuOpen && (
          <motion.div
            initial={{ opacity: 0, y: -20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            transition={{ duration: 0.2 }}
            className="fixed inset-x-0 top-[64px] z-40 bg-background/95 backdrop-blur-xl border-b border-border/40 shadow-lg md:hidden"
          >
            <div className="container mx-auto px-4 py-6 flex flex-col gap-4 text-center">
              <Link 
                href="/" 
                onClick={() => setIsMobileMenuOpen(false)}
                className="block py-3 text-lg font-medium text-muted-foreground hover:text-primary hover:bg-muted/50 rounded-xl transition-colors"
              >
                Home
              </Link>
              <Link 
                href="/upload" 
                onClick={() => setIsMobileMenuOpen(false)}
                className="block py-3 text-lg font-medium text-muted-foreground hover:text-primary hover:bg-muted/50 rounded-xl transition-colors"
              >
                Tools
              </Link>
              <Link 
                href="/dashboard" 
                onClick={() => setIsMobileMenuOpen(false)}
                className="block py-3 text-lg font-medium text-muted-foreground hover:text-primary hover:bg-muted/50 rounded-xl transition-colors"
              >
                Dashboard
              </Link>
              <button 
                onClick={() => setIsMobileMenuOpen(false)}
                className="w-full mt-2 px-4 py-3 rounded-xl bg-primary text-primary-foreground font-semibold hover:bg-primary/90 transition-all shadow-md"
              >
                Get Started
              </button>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </>
  );
}
