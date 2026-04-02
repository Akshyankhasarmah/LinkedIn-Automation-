const API = "http://localhost:8081";

// REGISTER USER
async function register() {

    try {

        let email = document.getElementById("email").value;
        let password = document.getElementById("password").value;
        let linkedin_email = document.getElementById("linkedin_email").value;
        let linkedin_password = document.getElementById("linkedin_password").value;

        let res = await fetch(API + "/register", {

            method: "POST",

            headers: {
                "Content-Type": "application/json"
            },

            body: JSON.stringify({
                email: email,
                password: password,
                linkedin_email: linkedin_email,
                linkedin_password: linkedin_password
            })

        });

        let msg = await res.text();

        alert(msg);

        if (res.ok) {
            window.location.href = "login.html";
        }

    } catch (err) {

        alert("Error connecting to server");
        console.log(err);

    }

}

// LOGIN USER
async function login() {

    try {

        let email = document.getElementById("email").value;
        let password = document.getElementById("password").value;

        let res = await fetch(API + "/login", {

            method: "POST",

            headers: {
                "Content-Type": "application/json"
            },

            body: JSON.stringify({
                email: email,
                password: password
            })

        });

        let msg = await res.text();

        alert(msg);

        if (res.ok) {
            window.location.href = "index.html";
        }

    } catch (err) {

        alert("Server not running");
        console.log(err);

    }

}

// START AUTOMATIC LINKEDIN LOGIN
async function autoLogin() {

    try {

        let res = await fetch(API + "/start");

        let msg = await res.text();

        alert(msg);

    } catch (err) {

        alert("Automation server error");

    }

}

// MANUAL FEED ANALYSIS
async function analyze() {

    try {

        let res = await fetch(API + "/analyze");

        let data = await res.json();

        document.getElementById("hiring").innerText = data.hiring;
        document.getElementById("technical").innerText = data.technical;
        document.getElementById("motivational").innerText = data.motivational;
        document.getElementById("other").innerText = data.other;
        document.getElementById("toxic").innerText = data.toxic;

    } catch (err) {

        alert("Feed analysis failed");

    }

}

// OPEN SCHEDULE PAGE
function openSchedule() {

    window.location.href = "schedule.html";

}

// OPEN DASHBOARD PAGE
function openDashboard() {

    window.location.href = "dashboard.html";

}

// OPEN FEED REPORT PAGE
function openReport() {

    window.location.href = "report.html";

}

// LOGOUT
function logout() {

    window.location.href = "login.html";

}
async function startAutomation() {

    let res = await fetch("http://localhost:8081/start")

    let msg = await res.text()

    alert(msg)

    location.reload()

}
async function loadDashboard() {

    try {
        let res = await fetch(API + "/dashboard-data")

        if (!res.ok) {
            console.error("Failed to fetch dashboard data")
            document.getElementById("score").innerText = "0%"
            return
        }

        let data = await res.json()

        // Set default values if data is null or undefined
        if (!data || !data.Hiring) {
            document.getElementById("hiring").innerText = "0"
            document.getElementById("technical").innerText = "0"
            document.getElementById("motivational").innerText = "0"
            document.getElementById("other").innerText = "0"
            document.getElementById("toxic").innerText = "0"
            document.getElementById("score").innerText = "0%"

            // Create empty chart
            createChart({
                Hiring: 0,
                Technical: 0,
                Motivational: 0,
                Other: 0,
                Toxic: 0,
                Total: 0
            })
            return
        }

        document.getElementById("hiring").innerText = data.Hiring || 0
        document.getElementById("technical").innerText = data.Technical || 0
        document.getElementById("motivational").innerText = data.Motivational || 0
        document.getElementById("other").innerText = data.Other || 0
        document.getElementById("toxic").innerText = data.Toxic || 0

        // Calculate score safely
        if (data.Total && data.Total > 0) {
            let score = Math.floor(((data.Hiring + data.Technical + data.Motivational) / data.Total) * 100)
            document.getElementById("score").innerText = score + "%"
        } else {
            document.getElementById("score").innerText = "0%"
        }

        createChart(data)
    } catch (err) {
        console.error("Dashboard error:", err)
        document.getElementById("score").innerText = "0%"
    }

}
function createChart(data) {

    const ctx = document.getElementById('feedChart')

    new Chart(ctx, {

        type: 'bar',

        data: {
            labels: ['Hiring', 'Technical', 'Motivational', 'Other', 'Toxic'],

            datasets: [{
                label: 'LinkedIn Feed Analysis',
                data: [
                    data.Hiring,
                    data.Technical,
                    data.Motivational,
                    data.Other,
                    data.Toxic
                ],

                backgroundColor: [
                    '#4CAF50',
                    '#2196F3',
                    '#FFC107',
                    '#9E9E9E',
                    '#F44336'
                ]

            }]
        },

        options: {
            responsive: true,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true
                }
            }
        }

    })

}

function schedule() {

    console.log("Button clicked");

    const time = document.getElementById("time").value;

    if (!time) {
        alert("Please select time");
        return;
    }

    fetch("http://localhost:8081/schedule", {
        method: "POST",
        headers: {
            "Content-Type": "application/x-www-form-urlencoded"
        },
        body: "time=" + encodeURIComponent(time)
    })
        .then(res => res.text())
        .then(data => {
            console.log("Response:", data);
            alert(data);
        })
        .catch(err => {
            console.error(err);
            alert("Error saving schedule");
        });
}