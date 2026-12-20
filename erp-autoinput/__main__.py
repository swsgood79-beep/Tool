import runpy,sys
if sys.argv[1:2]==['--read-screen']:
    del sys.argv[1]
    runpy.run_module('screen_reader',run_name='__main__')
else:
    runpy.run_module('erp_auto_input',run_name='__main__')
