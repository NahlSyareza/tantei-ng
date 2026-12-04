import type { LayoutServerLoad } from "./$types";
import { dev } from "$app/environment";

export const load: LayoutServerLoad = async ({request}) => {
    const userAgent = request.headers.get('user-agent') ?? ''
    const chUserAgentMobile = request.headers.get('sec-ch-ua-mobile')
    
    const isMobile = chUserAgentMobile == '?1' || /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(userAgent) 
    
    console.log(dev ? 'dev deployment' : 'prod deployment')
    
    return {isMobile, isLoading: false}
}