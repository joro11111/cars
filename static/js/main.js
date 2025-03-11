/**
 * Car Showcase - Main JavaScript
 * ===============================
 * 
 * This file contains all interactive functionality for the Car Showcase application.
 * It handles:
 * - UI interactions (hover effects, animations)
 * - Car selection for comparison
 * - Responsive layout adjustments
 * - Form submission and filtering
 * - URL parameter management
 * 
 * The code is organized by functionality and contains event listeners that are
 * attached when the DOM content is fully loaded.
 */

document.addEventListener('DOMContentLoaded', function() {
    // Add smooth scrolling to all internal links for better UX
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
        anchor.addEventListener('click', function (e) {
            e.preventDefault();
            
            document.querySelector(this.getAttribute('href')).scrollIntoView({
                behavior: 'smooth'
            });
        });
    });

    // Car image hover effect - Adds subtle zoom animation when hovering over car cards
    const carCards = document.querySelectorAll('.car-card');
    if (carCards.length > 0) {
        carCards.forEach(card => {
            card.addEventListener('mouseenter', function() {
                this.querySelector('.car-image img').style.transform = 'scale(1.05)';
            });
            
            card.addEventListener('mouseleave', function() {
                this.querySelector('.car-image img').style.transform = 'scale(1)';
            });
            
            // Add touch support for mobile devices to ensure hover effects work on touchscreens
            card.addEventListener('touchstart', function() {
                this.querySelector('.car-image img').style.transform = 'scale(1.05)';
            }, { passive: true });
            
            card.addEventListener('touchend', function() {
                this.querySelector('.car-image img').style.transform = 'scale(1)';
            }, { passive: true });
        });
    }

    // Car selection cards (specific to the compare page)
    initializeCompareCardSelection();

    // Responsive image handling - Ensure images load properly and handle errors gracefully
    const allImages = document.querySelectorAll('img');
    allImages.forEach(img => {
        img.addEventListener('error', function() {
            // If image fails to load, replace with placeholder
            this.src = 'https://via.placeholder.com/300x200?text=Car+Image';
            this.alt = 'Car image placeholder';
        });
        
        // Add loading="lazy" attribute for better performance and reduced bandwidth usage
        img.setAttribute('loading', 'lazy');
    });

    // Initialize filters with animations for smooth transitions
    const filterForm = document.getElementById('filter-form');
    if (filterForm) {
        // Smooth transitions when filtering - fade out current view while new results load
        filterForm.addEventListener('submit', function() {
            document.querySelector('.car-grid').style.opacity = '0.6';
            document.querySelector('.car-grid').style.transition = 'opacity 0.3s ease';
            
            // Reset opacity after page load (in case of no actual navigation)
            setTimeout(() => {
                document.querySelector('.car-grid').style.opacity = '1';
            }, 500);
        });
        
        // Add change event listeners to all selects for auto-submit on desktop
        // This provides immediate filtering without requiring the user to click submit
        const screenWidth = window.innerWidth;
        if (screenWidth >= 768) { // Only on larger devices
            const selectElements = filterForm.querySelectorAll('select');
            selectElements.forEach(select => {
                select.addEventListener('change', function() {
                    filterForm.submit();
                });
            });
        }
    }

    // Initialize URL parameter parsing for pre-selecting cars in comparison
    initializeComparisonSelection();
    
    // Handle window resize events for responsive adjustments
    window.addEventListener('resize', handleResize);
    
    // Call once on page load to set initial layout
    handleResize();
});

/**
 * Initialize car selection functionality for the compare page
 * Sets up event listeners for selecting cars to compare
 */
function initializeCompareCardSelection() {
    // Store click state to prevent rapid clicks from causing issues
    let isProcessing = false;
    
    // Direct selection on the compare page
    const comparisonGrid = document.querySelector('.car-selection-grid');
    if (comparisonGrid) {
        // Remove any old event listeners by replacing the grid to prevent duplicate handlers
        const newGrid = comparisonGrid.cloneNode(false);
        
        // Copy all child nodes to the new grid to maintain structure
        while (comparisonGrid.firstChild) {
            newGrid.appendChild(comparisonGrid.firstChild);
        }
        
        // Replace the old grid with the new one
        comparisonGrid.parentNode.replaceChild(newGrid, comparisonGrid);
        
        // Get all car selection cards
        const cards = document.querySelectorAll('.car-select-card');
        
        // Apply hover effects and click handlers to all cards
        cards.forEach(card => {
            // Hover effect - Elevate card and zoom image slightly
            card.addEventListener('mouseenter', function() {
                if (!this.classList.contains('selected')) {
                    this.style.transform = 'translateY(-5px)';
                    this.style.boxShadow = '0 10px 20px rgba(0, 0, 0, 0.15)';
                    const img = this.querySelector('.car-select-image img');
                    if (img) img.style.transform = 'scale(1.05)';
                }
            });
            
            card.addEventListener('mouseleave', function() {
                if (!this.classList.contains('selected')) {
                    this.style.transform = '';
                    this.style.boxShadow = '';
                    const img = this.querySelector('.car-select-image img');
                    if (img) img.style.transform = '';
                }
            });
            
            // Remove click handler from select button to prevent double firing
            const selectButton = card.querySelector('.select-car');
            if (selectButton) {
                // Clone the button to remove existing handlers
                const newButton = selectButton.cloneNode(true);
                selectButton.parentNode.replaceChild(newButton, selectButton);
                
                // Add a new click handler to the button that processes the selection
                // Get the fresh reference to the button after replacement
                const freshButton = card.querySelector('.select-car');
                freshButton.addEventListener('click', function(e) {
                    // Stop event from bubbling to prevent double triggering
                    e.stopPropagation();
                    
                    if (isProcessing) return;
                    isProcessing = true;
                    
                    // Process the selection directly
                    toggleCardSelection(card);
                    
                    // Reset processing flag
                    setTimeout(() => {
                        isProcessing = false;
                    }, 300);
                });
            }
            
            // Add direct click handler to each card for better user experience
            card.addEventListener('click', function(e) {
                // Don't handle if the click was on or inside a button (buttons have their own handlers)
                if (e.target.classList.contains('select-car') || e.target.closest('.select-car')) {
                    return;
                }
                
                if (isProcessing) return;
                isProcessing = true;
                
                // Process the selection
                toggleCardSelection(this);
                
                // Reset processing flag after processing completes
                setTimeout(() => {
                    isProcessing = false;
                }, 300);
            });
        });
    }
}

/**
 * Toggle selection state of a car card in the comparison view
 * @param {HTMLElement} card - The car card element to toggle
 */
function toggleCardSelection(card) {
    // Prevent toggling for cards that are in transition
    if (card.classList.contains('processing')) {
        return;
    }
    
    // Mark card as being processed to prevent multiple simultaneous operations
    card.classList.add('processing');
    
    // Provide immediate visual feedback before processing
    card.style.transition = 'all 0.2s ease';
    
    // Get all currently selected cards
    const selectedCards = document.querySelectorAll('.car-select-card.selected');
    
    // If card is already selected, deselect it
    if (card.classList.contains('selected')) {
        card.classList.remove('selected');
        const button = card.querySelector('.select-car');
        if (button) {
            button.textContent = 'Select';
        }
        
        // Add a visual feedback animation
        card.style.transform = 'translateY(0)';
        
        // Reset card styles after animation completes
        setTimeout(() => {
            card.style.transform = '';
            card.style.boxShadow = '';
            card.classList.remove('processing');
        }, 300);
        
        // Update URL parameter to reflect selection change
        updateComparisonParams();
        return;
    }
    
    // If we already have 2 cars selected, don't allow more
    if (selectedCards.length >= 2) {
        // Show a message that only 2 cars can be compared at once
        const message = document.createElement('div');
        message.className = 'error-message comparison-limit';
        message.innerHTML = '<p>You can only compare 2 cars at a time. Please deselect one first.</p>';
        
        // Check if message already exists to avoid duplicates
        const existingMessage = document.querySelector('.comparison-limit');
        if (!existingMessage) {
            const compareSelect = document.querySelector('.compare-select');
            compareSelect.insertBefore(message, compareSelect.querySelector('.car-selection-grid'));
            
            // Flash the selected cards to indicate they need to be deselected
            selectedCards.forEach(selectedCard => {
                selectedCard.style.animation = 'flash 0.5s ease';
                setTimeout(() => {
                    selectedCard.style.animation = '';
                }, 1000);
            });
            
            // Auto-remove after 3 seconds for better UX
            setTimeout(() => {
                message.style.opacity = '0';
                message.style.transition = 'opacity 0.5s ease';
                setTimeout(() => {
                    if (message.parentNode) {
                        message.parentNode.removeChild(message);
                    }
                }, 500);
            }, 3000);
        }
        
        card.classList.remove('processing');
        return;
    }
    
    // Otherwise, select the card
    card.classList.add('selected');
    const button = card.querySelector('.select-car');
    if (button) {
        button.textContent = 'Selected';
    }
    
    // Add a visual feedback animation
    card.style.transform = 'translateY(-5px)';
    card.style.boxShadow = '0 10px 20px rgba(0, 0, 0, 0.15)';
    
    // Update URL parameter to reflect selection
    updateComparisonParams();
    
    // If we now have 2 cars selected, redirect to comparison page after a short delay
    if (document.querySelectorAll('.car-select-card.selected').length === 2) {
        // Show loading indicator to inform user that comparison is being prepared
        const loadingDiv = document.createElement('div');
        loadingDiv.className = 'loading-indicator';
        loadingDiv.innerHTML = '<p>Preparing comparison...</p>';
        loadingDiv.style.textAlign = 'center';
        loadingDiv.style.padding = '15px';
        loadingDiv.style.backgroundColor = '#e3f2fd';
        loadingDiv.style.borderRadius = '8px';
        loadingDiv.style.margin = '20px 0';
        
        const compareSelect = document.querySelector('.compare-select');
        compareSelect.insertBefore(loadingDiv, compareSelect.querySelector('.car-selection-grid'));
        
        setTimeout(redirectToComparison, 800);
    } else {
        // Mark processing as done after a short delay
        setTimeout(() => {
            card.classList.remove('processing');
        }, 300);
    }
}

// Function to update URL parameters based on selected cars
function updateComparisonParams() {
    const selectedCards = document.querySelectorAll('.car-select-card.selected');
    const urlParams = new URLSearchParams(window.location.search);
    
    // Clear existing car parameters
    urlParams.delete('car1');
    urlParams.delete('car2');
    
    // Add selected cars
    selectedCards.forEach((card, index) => {
        const carId = card.getAttribute('data-id');
        urlParams.set(`car${index + 1}`, carId);
    });
    
    // Update URL without reloading the page
    const newUrl = `${window.location.pathname}?${urlParams.toString()}`;
    window.history.replaceState({}, '', newUrl);
}

// Function to redirect to comparison page
function redirectToComparison() {
    const selectedCards = document.querySelectorAll('.car-select-card.selected');
    if (selectedCards.length === 2) {
        const car1 = selectedCards[0].getAttribute('data-id');
        const car2 = selectedCards[1].getAttribute('data-id');
        
        window.location.href = `/compare?car1=${car1}&car2=${car2}`;
    }
}

// Function to initialize card selection based on URL parameters
function initializeComparisonSelection() {
    const urlParams = new URLSearchParams(window.location.search);
    const car1 = urlParams.get('car1');
    
    if (car1) {
        const card = document.querySelector(`.car-select-card[data-id="${car1}"]`);
        if (card) {
            card.classList.add('selected');
            card.querySelector('.select-car').textContent = 'Selected';
        }
    }
}

// Function to handle responsive adjustments on window resize
function handleResize() {
    const windowWidth = window.innerWidth;
    
    // Comparison grid special handling
    const comparisonGrid = document.querySelector('.comparison-grid');
    if (comparisonGrid) {
        if (windowWidth <= 576) {
            // If already transformed to mobile view, no need to do anything
            if (!comparisonGrid.classList.contains('mobile-view')) {
                transformToMobileComparisonView(comparisonGrid);
            }
        } else {
            // If already in desktop view, no need to do anything
            if (comparisonGrid.classList.contains('mobile-view')) {
                transformToDesktopComparisonView(comparisonGrid);
            }
        }
    }
    
    // Adjust image sizes proportionally
    adjustImageSizes();
}

// Function to transform comparison grid to mobile-friendly view
function transformToMobileComparisonView(grid) {
    grid.classList.add('mobile-view');
    // Mobile-specific handling can be added here if needed
}

// Function to transform comparison grid back to desktop view
function transformToDesktopComparisonView(grid) {
    grid.classList.remove('mobile-view');
    // Desktop-specific handling can be added here if needed
}

// Function to ensure images maintain proper aspect ratios
function adjustImageSizes() {
    const carImageContainers = document.querySelectorAll('.car-image, .car-details-image, .car-select-image');
    carImageContainers.forEach(container => {
        const img = container.querySelector('img');
        if (img) {
            // Make sure the image fills its container while maintaining aspect ratio
            img.style.objectFit = 'cover';
        }
    });
} 