import { useState, useEffect, useRef } from 'react';

export const useSidebarState = () => {
    const [isCollapsed, setIsCollapsed] = useState(false);
    const observerRef = useRef<MutationObserver | null>(null);

    useEffect(() => {
        const selector = "[data-slot='sidebar']";
        const sidebarElement = document.querySelector(selector);

        if (!sidebarElement) {
            console.warn("Sidebar element not found. Make sure the selector is correct.");
            return;
        }

        const updateState = () => {
            const state = sidebarElement.getAttribute('data-state');
            const collapsible = sidebarElement.getAttribute('data-collapsible');
            setIsCollapsed(state === 'collapsed' || collapsible === 'icon');
        };

        // Set initial state
        updateState();

        // Setup MutationObserver
        observerRef.current = new MutationObserver((mutationsList) => {
            for (let mutation of mutationsList) {
                if (mutation.type === 'attributes' && (mutation.attributeName === 'data-state' || mutation.attributeName === 'data-collapsible')) {
                    updateState();
                }
            }
        });

        observerRef.current.observe(sidebarElement, {
            attributes: true,
            attributeFilter: ['data-state', 'data-collapsible'],
        });

        return () => {
            if (observerRef.current) {
                observerRef.current.disconnect();
            }
        };
    }, []);

    return { isCollapsed };
};