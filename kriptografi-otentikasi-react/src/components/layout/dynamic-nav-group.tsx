"use client"

import { ReactNode, useEffect, useRef, useState } from "react";
import { ChevronRight, HomeIcon, LocateFixed, Newspaper, Calendar, DollarSign, Settings, Users2, MenuSquare, CreditCard } from "lucide-react";
import { RiCommunityLine } from "react-icons/ri";
import {
    SidebarGroup,
    SidebarGroupLabel,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarMenuSub,
    SidebarMenuSubButton,
    SidebarMenuSubItem,
    useSidebar,
} from "@/components/ui/sidebar";
import { Badge } from "../ui/badge";

// Gantilah hook ini dengan fungsi yang sesuai dengan router Anda
// Contoh berikut menggunakan window.location, Anda bisa ganti sesuai router pilihan
function useCurrentPath() {
    if (typeof window !== 'undefined') {
        return window.location.pathname;
    }
    return '/';
}

import type { LucideIcon } from "lucide-react";
import type { IconType } from "react-icons";

interface NavItem {
    title: string;
    url: string;
    icon?: LucideIcon | IconType;
    badge?: string;
    items?: NavItem[];
}

interface DynamicNavGroupProps {
    environmentId?: string; // Opsi: jika ada, berarti sedang di dalam lingkungan
    environmentName?: string; // Opsi: nama lingkungan untuk tampilan
}

export function DynamicNavGroup({ environmentId, environmentName }: DynamicNavGroupProps) {
    const { setOpenMobile } = useSidebar();
    const pathname = useCurrentPath();

    const [isCollapsibleIconMode, setIsCollapsibleIconMode] = useState(false);
    const sidebarRef = useRef<HTMLElement | null>(null);
    const observerRef = useRef<MutationObserver | null>(null);

    useEffect(() => {
        const sidebarElement = document.querySelector("[data-slot='sidebar']");
        if (!sidebarElement) {
            console.warn("Sidebar element not found. Cannot detect collapsible state.");
            return;
        }

        sidebarRef.current = sidebarElement as HTMLElement;

        const updateCollapsibleState = () => {
            const collapsibleState = sidebarElement.getAttribute('data-collapsible');
            setIsCollapsibleIconMode(collapsibleState === 'icon');
        };

        updateCollapsibleState();

        observerRef.current = new MutationObserver((mutationsList) => {
            for (let mutation of mutationsList) {
                if (mutation.type === 'attributes' && mutation.attributeName === 'data-collapsible') {
                    updateCollapsibleState();
                }
            }
        });

        observerRef.current.observe(sidebarElement, {
            attributes: true,
            attributeFilter: ['data-collapsible'],
        });

        return () => {
            if (observerRef.current) {
                observerRef.current.disconnect();
            }
        };
    }, []);

    const handleClick = () => {
        setOpenMobile(false);
    };

    // Data navigasi default
    const defaultNavItems: NavItem[] = [
        {
            title: "Lingkungan",
            url: "/lingkungan",
            icon: RiCommunityLine,
        },
        {
            title: "List Paket",
            icon: MenuSquare,
            url: "/paket",
        },
        {
            title: "Langganan",
            url: "/langganan",
            icon: CreditCard,
        },
    ];

    // Data submenu lingkungan
    const environmentSubItems: NavItem[] = environmentId ? [
        { title: "Beranda", url: `/lingkungan/${environmentId}`, icon: HomeIcon },
        { title: "Warga", url: `/lingkungan/${environmentId}/warga`, icon: Users2 },
        { title: "Rumah", url: `/lingkungan/${environmentId}/rumah`, icon: LocateFixed },
        { title: "Berita", url: `/lingkungan/${environmentId}/berita`, icon: Newspaper },
        { title: "Agenda", url: `/lingkungan/${environmentId}/agenda`, icon: Calendar },
        { title: "Iuran", url: `/lingkungan/${environmentId}/iuran`, icon: DollarSign },
        { title: "Pengaturan", url: `/lingkungan/${environmentId}/pengaturan`, icon: Settings },
    ] : [];

    // Data navigasi tetap (Paket & Langganan) saat di dalam lingkungan
    const persistentItems: NavItem[] = [
        {
            title: "List Paket",
            icon: MenuSquare,
            url: "/paket",
        },
        {
            title: "Langganan",
            url: "/langganan",
            icon: CreditCard,
        },
    ];

    // Tentukan item navigasi berdasarkan apakah sedang di dalam lingkungan
    let finalNavItems: NavItem[] = defaultNavItems;
    if (environmentId) {
        finalNavItems = [
            {
                title: "Lingkungan",
                url: "/lingkungan", // Kembali ke daftar lingkungan
                icon: RiCommunityLine,
                items: environmentSubItems, // Submenu
            },
            ...persistentItems, // Paket & Langganan tetap muncul
        ];
    }

    const checkIsActive = (href: string, item: NavItem, mainNav = false) => {
        return (
            href === item.url ||
            href.split("?")[0] === item.url ||
            !!item?.items?.filter((i) => i.url === href).length ||
            (mainNav &&
                href.split("/")[1] !== "" &&
                href.split("/")[1] === item?.url?.split("/")[1])
        );
    };

    const NavBadge = ({ children }: { children: ReactNode }) => (
        <Badge className="rounded-full px-1 py-0 text-xs">{children}</Badge>
    );

    // Jika mode collapsible, render semua sebagai flat list di satu group
    if (isCollapsibleIconMode) {
        const allFlatItems: NavItem[] = [];
        finalNavItems.forEach(item => {
            allFlatItems.push(item); // Item utama
            if (item.items) {
                allFlatItems.push(...item.items); // Submenu
            }
        });

        return (
            <SidebarGroup>
                <SidebarGroupLabel>{environmentId ? "Pages" : "Pages"}</SidebarGroupLabel>
                <SidebarMenu>
                    {allFlatItems.map((item) => {
                        const linkProps = {
                            href: item.url,
                            onClick: handleClick,
                            style: { textDecoration: 'none' },
                        };

                        return (
                            <SidebarMenuItem key={item.url}>
                                <SidebarMenuButton
                                    asChild
                                    isActive={checkIsActive(pathname, item)}
                                    tooltip={item.title}
                                >
                                    <a {...linkProps}>
                                        {item.icon && <item.icon />}
                                        <span>{item.title}</span>
                                        {item.badge && <NavBadge>{item.badge}</NavBadge>}
                                    </a>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        );
                    })}
                </SidebarMenu>
            </SidebarGroup>
        );
    }

    // Mode normal (tidak collapsible)
    return (
        <SidebarGroup>
            <SidebarGroupLabel>{environmentId ? "Pages" : "Pages"}</SidebarGroupLabel>
            <SidebarMenu>
                {finalNavItems.map(item => {
                    if (!item.items || item.items.length === 0) {
                        // Item biasa tanpa submenu
                        const linkProps = {
                            href: item.url,
                            onClick: handleClick,
                            style: { textDecoration: 'none' },
                        };

                        return (
                            <SidebarMenuItem key={item.url}>
                                <SidebarMenuButton
                                    asChild
                                    isActive={checkIsActive(pathname, item, true)}
                                    tooltip={item.title}
                                >
                                    <a {...linkProps}>
                                        {item.icon && <item.icon />}
                                        <span>{item.title}</span>
                                        {item.badge && <NavBadge>{item.badge}</NavBadge>}
                                    </a>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        );
                    } else {
                        // Item dengan submenu - hanya muncul saat di dalam lingkungan
                        // Render item utama sebagai tombol biasa, lalu submenu di bawahnya
                        return (
                            <div key={item.title}>
                                {/* Item utama "Lingkungan" - hanya bisa di-klik, bukan collapsible */}
                                <SidebarMenuItem>
                                    <SidebarMenuButton
                                        asChild
                                        isActive={checkIsActive(pathname, item, true)}
                                        tooltip={item.title}
                                    >
                                        <a href={item.url} onClick={handleClick} style={{ textDecoration: 'none' }}>
                                            {item.icon && <item.icon />}
                                            <span>{item.title}</span>
                                            {item.badge && <NavBadge>{item.badge}</NavBadge>}
                                        </a>
                                    </SidebarMenuButton>
                                </SidebarMenuItem>

                                <SidebarMenuItem>
                                    {pathname.split("/")[1] === item.url.split("/")[1] && (
                                        <span className="ms-4 text-[10px] text-muted-foreground">
                                            {environmentId}
                                        </span>
                                    )}
                                </SidebarMenuItem>
                                {/* Submenu - muncul langsung di bawah item utama */}
                                <SidebarMenuSub>
                                    {item.items.map((subItem) => {
                                        const subLinkProps = {
                                            href: subItem.url,
                                            onClick: handleClick,
                                            style: { textDecoration: 'none' },
                                        };

                                        return (
                                            <SidebarMenuSubItem key={subItem.url}>
                                                <SidebarMenuSubButton
                                                    asChild
                                                    isActive={checkIsActive(pathname, subItem)}
                                                >
                                                    <a {...subLinkProps}>
                                                        {subItem.icon && <subItem.icon />}
                                                        <span>{subItem.title}</span>
                                                        {subItem.badge && (
                                                            <NavBadge>{subItem.badge}</NavBadge>
                                                        )}
                                                    </a>
                                                </SidebarMenuSubButton>
                                            </SidebarMenuSubItem>
                                        );
                                    })}
                                </SidebarMenuSub>
                            </div>
                        );
                    }
                })}
            </SidebarMenu>
        </SidebarGroup>
    );
}