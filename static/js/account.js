const accountDialog = document.getElementById('account-dialog');

document.getElementById('account-open').addEventListener('click', () => accountDialog.showModal());
accountDialog.querySelector('[data-close]').addEventListener('click', () => accountDialog.close());
