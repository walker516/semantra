"use client";

import React, { useState } from "react";
import { AppBar, Toolbar, Typography, IconButton, Box } from "@mui/material";
import MenuIcon from "@mui/icons-material/Menu";
import LogoutIcon from "@mui/icons-material/Logout";

export default function Header() {
  const [sidebarOpen, setSidebarOpen] = useState(false);

  return (
    <Box sx={{ flexGrow: 1 }}>
      <AppBar position="fixed" sx={{ boxShadow: 1 }}>
        <Toolbar>
          <IconButton
            aria-label="open sidebar"
            size="large"
            color="inherit"
            onClick={() => setSidebarOpen(!sidebarOpen)}
          >
            <MenuIcon />
          </IconButton>

          <Typography variant="h6" sx={{ flexGrow: 1 }}>
            TEST
          </Typography>

          <IconButton
            aria-label="logout"
            sx={{ color: "black", "&:hover": { color: "red" } }}
            onClick={() => alert("Logged out")}
          >
            <LogoutIcon />
          </IconButton>
        </Toolbar>
      </AppBar>
    </Box>
  );
}
