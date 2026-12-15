const { chromium } = require('playwright');
(async()=>{
 const browser=await chromium.launch({...(process.env.BIRDIE_CHROME_PATH ? {executablePath:process.env.BIRDIE_CHROME_PATH}: {}),headless:true});
 try {
 const context=await browser.newContext();
 const page=await context.newPage();
 const base=process.env.BIRDIE_BASE_URL || 'http://127.0.0.1:5173';
 if(!process.env.BIRDIE_TEST_EMAIL || !process.env.BIRDIE_TEST_PASSWORD)throw Error('Test learner credentials required');
 const login=await context.request.post(base+'/api/v1/auth/login',{data:{email:process.env.BIRDIE_TEST_EMAIL,password:process.env.BIRDIE_TEST_PASSWORD},headers:{Origin:base}});
 if(login.status()!==200)throw Error('Login status '+login.status());
 console.log('login:200');
 await page.goto(base+'/learn/lessons/50000000-0000-4000-8000-000000000001');
 await page.getByRole('button',{name:'Ask Birdie',exact:true}).click({timeout:15000});
 const input=page.getByRole('textbox',{name:'Question for Birdie'});
 await input.waitFor();
 await page.waitForFunction(()=>!document.querySelector('textarea')?.disabled);
 const prior=Number(await page.getByRole('progressbar').getAttribute('value'));
 console.log('prepare: widget ready; '+prior+' tokens remaining');
 await input.fill('Explain the difference between since and for briefly.');
 const response=page.waitForResponse(r=>r.url().endsWith('/api/birdie/chat')&&r.request().method()==='POST');
 await page.getByRole('button',{name:'Send question',exact:true}).click();
 const chat=await response; console.log('prepare chat HTTP:'+chat.status());
 if(chat.status()!==200)throw Error('Chat status '+chat.status());
 await page.locator('[aria-label="Birdie conversation"]').getByText('Explain the difference between since and for briefly.',{exact:true}).waitFor();
 await page.waitForFunction(()=>document.querySelector('[aria-label="Birdie conversation"]')?.querySelectorAll('p').length>1);
 await page.waitForFunction(prior => {
   const meter=document.querySelector('progress');
   return meter && meter.value < prior;
 },prior);
 console.log('prepare: account quota decreases after real response');
 await page.goto(base+'/learn/map');
 await page.getByRole('button',{name:'Ask Birdie (B)',exact:true}).waitFor();
 await page.keyboard.press('KeyB');
 const dialog=page.getByRole('dialog',{name:'Chat with Birdie'});
 await dialog.waitFor({timeout:15000});
 await dialog.getByRole('textbox',{name:'Question for Birdie'}).waitFor();
 await dialog.getByRole('progressbar').waitFor();
 console.log('map:B opens modal with account quota');
 await dialog.getByRole('button',{name:'Close',exact:true}).click();
 await dialog.waitFor({state:'detached'});
 await page.getByRole('button',{name:'Ask Birdie (B)',exact:true}).click();
 await dialog.waitFor();
 await page.keyboard.press('Escape');
 await dialog.waitFor({state:'detached'});
 console.log('map:button opens; Close and Escape dismiss');
 } finally {await browser.close();}
})().catch(e=>{console.error(e.message);process.exitCode=1});
