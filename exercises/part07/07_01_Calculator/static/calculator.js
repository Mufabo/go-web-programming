// readNumber returns the number in the input field with the given id.
function readNumber(id) {
    return Number(document.getElementById(id).value);
}

// showResult shows a result on the page.
function showResult(result) {
    document.getElementById("result").textContent = result;
}

function plus() {
    showResult(readNumber("first") + readNumber("second"));
}

function times() {
    showResult(readNumber("first") * readNumber("second"));
}

document.getElementById("plus").addEventListener("click", plus);
document.getElementById("times").addEventListener("click", times);
